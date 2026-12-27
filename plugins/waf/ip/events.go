package ippolicy

import (
	"context"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const recentEventLimit = 100

// A busy Web stage shares the WAF plugin ID. Ask for each IP code before
// pagination, otherwise Web traffic could hide every IP decision. The two
// ordered host reads run concurrently and the UI gets one bounded window.
func (controller *Controller) recentIPEvents(ctx context.Context, query pluginsdk.EventListRequest) ([]pluginsdk.PolicyEvent, string) {
	codes := [...]string{"ip.rule_match", "ip.check_failure"}
	var pages [len(codes)][]pluginsdk.PolicyEvent
	var failed [len(codes)]bool
	var group sync.WaitGroup
	for i, code := range codes {
		group.Go(func() {
			request := query
			request.Code = code
			request.Limit = recentEventLimit
			var response pluginsdk.EventListResponse
			if err := controller.runtime.Call(ctx, pluginsdk.HostRuntimeCall{
				Operation: pluginsdk.HostRuntimeEventList, Payload: mustJSON(request),
			}, &response); err != nil {
				failed[i] = true
				return
			}
			events := response.Events[:0]
			for j := range response.Events {
				event := &response.Events[j]
				if event.Code != code || (event.AgentID != "" && event.AgentID != query.AgentID) ||
					(event.Context != nil && event.Context.NodeID != "" && event.Context.NodeID != query.AgentID) {
					continue
				}
				events = append(events, *event)
				if len(events) == recentEventLimit {
					break
				}
			}
			pages[i] = events
		})
	}
	group.Wait()
	matches, failures := pages[0], pages[1]
	issue := ""
	if failed[0] || failed[1] {
		issue = "部分诊断事件暂时不可用"
		if len(matches)+len(failures) == 0 {
			return nil, "诊断事件暂时不可用"
		}
	}
	if len(matches) == 0 {
		return failures, issue
	}
	if len(failures) == 0 {
		return matches, issue
	}
	merged := make([]pluginsdk.PolicyEvent, 0, min(recentEventLimit, len(matches)+len(failures)))
	for len(merged) < recentEventLimit && len(matches) > 0 && len(failures) > 0 {
		matchedAt, _ := time.Parse(time.RFC3339Nano, matches[0].CreatedAt)
		failedAt, _ := time.Parse(time.RFC3339Nano, failures[0].CreatedAt)
		if matchedAt.After(failedAt) {
			merged = append(merged, matches[0])
			matches = matches[1:]
		} else {
			merged = append(merged, failures[0])
			failures = failures[1:]
		}
	}
	for _, remaining := range [][]pluginsdk.PolicyEvent{matches, failures} {
		merged = append(merged, remaining[:min(len(remaining), recentEventLimit-len(merged))]...)
	}
	return merged, issue
}
