package dockerapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"sync"
	"time"
)

// A single plugin.call is bounded by the host and Agent RPC deadlines.
// A controller generation owns the work. Reconnecting callers only poll
// the original ticket, never replay a potentially destructive command.
const (
	agentJobQuery     = "job.status"
	agentJobReady     = "job.ready"
	agentJobCancel    = "job.cancel"
	agentJobPoll      = 5 * time.Second
	agentJobRetention = 90 * time.Second
)

func agentJobAction(name, action string) bool {
	switch name {
	case pluginCallBackupPackName:
		return action == backupPackActionPack
	case pluginCallVolumeName:
		return action == volumeActionArchive || action == volumeActionBindArchive || action == volumeActionRestore
	case pluginCallBackupS3Name:
		return action == backupS3ActionUpload || action == backupS3ActionDownload
	case pluginCallBackupRestoreName:
		return action == backupRestoreActionRestore
	case pluginCallComposeName:
		return action == "start" || action == "stop" || action == "restart" || action == "remove"
	}
	return false
}

type agentJobTable struct {
	mu   sync.Mutex
	jobs map[string]*agentJob
}

type agentJob struct {
	generation, agent, name, app string
	done                         chan struct{}
	cancel                       context.CancelFunc
	result                       []byte
}

type agentJobRequest struct {
	Ticket string `json:"agent_job_id"`
	Agent  string `json:"agent_id"`
	Name   string `json:"job_name"`
	App    string `json:"app_id"`
	Action string `json:"action"`
}

type agentJobReply struct {
	Accepted bool   `json:"accepted,omitempty"`
	State    string `json:"agent_job_state"`
	Stage    string `json:"failed_stage,omitempty"`
}

func (table *agentJobTable) reset() {
	table.mu.Lock()
	defer table.mu.Unlock()
	for _, job := range table.jobs {
		job.cancel()
	}
	clear(table.jobs)
}

func (controller *Controller) callAgentJob(ctx context.Context, generation, name string, payload []byte, input agentJobRequest) ([]byte, error) {
	if !validAgentID(input.Agent) || !validID(input.App) || generation == "" || len(input.Ticket) != 32 {
		return nil, ErrTypedHandlesUnavailable
	}
	if _, err := hex.DecodeString(input.Ticket); err != nil {
		return nil, ErrTypedHandlesUnavailable
	}
	table := &controller.agentJobs
	table.mu.Lock()
	job := table.jobs[input.Ticket]
	if name == agentJobQuery || name == agentJobCancel {
		table.mu.Unlock()
		if job == nil || job.generation != generation || job.agent != input.Agent || job.name != input.Name || job.app != input.App {
			return json.Marshal(agentJobReply{State: "unknown"})
		}
		if name == agentJobCancel {
			job.cancel()
			return json.Marshal(agentJobReply{State: "canceling"})
		}
	} else {
		if !agentJobAction(name, input.Action) || job != nil || len(table.jobs) >= 128 {
			table.mu.Unlock()
			return json.Marshal(agentJobReply{State: "rejected"})
		}
		active := 0
		for _, other := range table.jobs {
			select {
			case <-other.done:
				continue
			default:
			}
			active++
			if other.app == input.App || active >= 8 {
				table.mu.Unlock()
				return json.Marshal(agentJobReply{State: "busy"})
			}
		}
		if table.jobs == nil {
			table.jobs = make(map[string]*agentJob)
		}
		timeout := defaultAsyncJobTimeout
		if name == pluginCallComposeName {
			timeout = 2 * time.Minute
		}
		work, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		job = &agentJob{generation: generation, agent: input.Agent, app: input.App, name: name, cancel: cancel, done: make(chan struct{})}
		table.jobs[input.Ticket] = job
		table.mu.Unlock()
		body := bytes.Clone(payload)
		go func() {
			defer clear(body)
			defer cancel()
			defer func() {
				if recover() != nil || len(job.result) == 0 {
					job.result, _ = json.Marshal(agentJobReply{State: "failed"})
				}
				close(job.done)
				time.AfterFunc(agentJobRetention, func() {
					table.mu.Lock()
					defer table.mu.Unlock()
					if table.jobs[input.Ticket] == job {
						delete(table.jobs, input.Ticket)
					}
				})
			}()
			output, err := controller.callDirect(work, name, body)
			if err != nil {
				reply := agentJobReply{State: "failed"}
				if stage := closedBackupPluginCallError(name, err); stage != nil {
					reply.Stage = stage.Error()
				}
				output, _ = json.Marshal(reply)
			}
			job.result = output
		}()
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-job.done:
		return bytes.Clone(job.result), nil
	case <-time.After(agentJobPoll):
		return json.Marshal(agentJobReply{State: "pending"})
	}
}

var errAgentJobUnconfirmed = errors.New("agent job unconfirmed")

func (runtime *hostCapabilityRuntime) runAgentJob(ctx context.Context, agentID, name string, body map[string]any, result any) error {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return ErrTypedHandlesUnavailable
	}
	ticket := hex.EncodeToString(nonce[:])
	start := maps.Clone(body)
	start["agent_job_id"] = ticket
	status := map[string]any{"agent_id": agentID, "app_id": body["app_id"], "job_name": name, "agent_job_id": ticket}
	ctx, cancel := context.WithTimeout(ctx, defaultAsyncJobTimeout)
	defer cancel()
	defer func() {
		if ctx.Err() != nil {
			cleanup, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer finish()
			_ = runtime.directPluginCall(cleanup, agentID, agentJobCancel, status, nil)
		}
	}()
	var raw json.RawMessage
	err := runtime.directPluginCall(ctx, agentID, name, start, &raw)
	var unavailableSince time.Time
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			var reply agentJobReply
			if json.Unmarshal(raw, &reply) != nil {
				return ErrTypedHandlesUnavailable
			}
			switch reply.State {
			case "":
				if !reply.Accepted {
					return errAgentJobUnconfirmed
				}
				if result != nil && json.Unmarshal(raw, result) != nil {
					return ErrTypedHandlesUnavailable
				}
				return nil
			case "pending":
				unavailableSince = time.Time{}
			case "unknown":
				return errAgentJobUnconfirmed
			case "busy":
				return ErrAppOperationInProgress
			default:
				if stage := closedBackupPluginCallError(name, errors.New(reply.Stage)); stage != nil {
					return stage
				}
				return ErrTypedHandlesUnavailable
			}
		} else {
			if unavailableSince.IsZero() {
				unavailableSince = time.Now()
			}
			if time.Since(unavailableSince) >= time.Minute {
				return errAgentJobUnconfirmed
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
		raw = nil
		err = runtime.directPluginCall(ctx, agentID, agentJobQuery, status, &raw)
	}
}

// Probe only the read-only channel before taking down HTTP routes or
// attempting a lifecycle command. A missed probe is safe to retry.
func (runtime *hostCapabilityRuntime) waitForAgentJobs(ctx context.Context, agentID string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for {
		var ready struct {
			Ready bool `json:"ready"`
		}
		if err := runtime.directPluginCall(ctx, agentID, agentJobReady, map[string]any{"agent_id": agentID}, &ready); err == nil && ready.Ready {
			return nil
		}
		select {
		case <-ctx.Done():
			return ErrAgentOffline
		case <-time.After(time.Second):
		}
	}
}
