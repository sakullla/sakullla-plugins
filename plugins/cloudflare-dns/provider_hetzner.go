package cloudflaredns

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type hetznerRecord struct {
	Value   string `json:"value"`
	Comment string `json:"comment,omitempty"`
}

type hetznerResponse struct {
	RRSet *struct {
		Name, Type string
		Records    []hetznerRecord
	}
	Action struct {
		ID     int64
		Status string
	}
	Error *struct{ Code, Message string }
}

func (client *providerDNSClient) hetznerChange(ctx context.Context, credential providerCredential, zone string, record domesticRecord, ensure bool) (string, error) {
	base := "/v1/zones/" + url.PathEscape(zone) + "/rrsets"
	path := base + "/" + url.PathEscape(record.Name) + "/" + record.Type
	response, err := client.hetznerCall(ctx, credential, path, nil)
	if err != nil {
		return "", err
	}
	set := response.RRSet
	if set == nil {
		if response.Error == nil || response.Error.Code != "not_found" {
			return "", providerFailure(credential, "", "missing record set")
		}
		if !ensure {
			return domesticOutcomeAbsent, nil
		}
		return client.hetznerMutation(ctx, credential, base, map[string]any{
			"name": record.Name, "type": record.Type, "ttl": record.TTL,
			"records": []hetznerRecord{{Value: formatRRValue(record.Type, record.Content)}},
		}, domesticOutcomeCreated)
	}
	if !sameIdentity(set.Type, set.Name, record) || set.Records == nil {
		return "", providerFailure(credential, "", "unexpected record set")
	}
	for _, item := range set.Records {
		value := item.Value
		if record.Type == "TXT" {
			value = unquoteRRTXT(value)
		}
		if sameRecordContent(record.Type, value, record.Content) {
			if ensure {
				return domesticOutcomeUnchanged, nil
			}
			// Remove just the challenge, even when more values arrive concurrently.
			return client.hetznerMutation(ctx, credential, path+"/actions/remove_records", map[string]any{
				"records": []hetznerRecord{{Value: item.Value}},
			}, domesticOutcomeDeleted)
		}
	}
	if !ensure {
		return domesticOutcomeAbsent, nil
	}
	if record.Type == "TXT" {
		return client.hetznerMutation(ctx, credential, path+"/actions/add_records", map[string]any{
			"records": []hetznerRecord{{Value: formatRRValue(record.Type, record.Content)}},
		}, domesticOutcomeCreated)
	}
	if len(set.Records) == 0 {
		set.Records = append(set.Records, hetznerRecord{})
	}
	set.Records[0].Value = record.Content
	return client.hetznerMutation(ctx, credential, path+"/actions/set_records", map[string]any{"records": set.Records}, domesticOutcomeUpdated)
}

// Hetzner Cloud returns asynchronous actions, including for a new RRset.
func (client *providerDNSClient) hetznerMutation(ctx context.Context, credential providerCredential, path string, payload any, outcome string) (string, error) {
	response, err := client.hetznerCall(ctx, credential, path, payload)
	if err != nil {
		return "", err
	}
	id := response.Action.ID
	for attempt := 0; response.Action.Status == "running" && id > 0 && attempt < 20; attempt++ {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
		response, err = client.hetznerCall(ctx, credential, "/v1/zones/actions/"+strconv.FormatInt(id, 10), nil)
		if err != nil {
			return "", err
		}
	}
	if id <= 0 || response.Action.ID != id || response.Action.Status != "success" {
		return "", providerFailure(credential, "", "zone action did not complete successfully")
	}
	return outcome, nil
}

func (client *providerDNSClient) hetznerCall(ctx context.Context, credential providerCredential, path string, payload any) (hetznerResponse, error) {
	var response hetznerResponse
	endpoint, _, err := client.resolve(ProviderHetzner)
	if err != nil {
		return response, err
	}
	var body []byte
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPost
		body, err = json.Marshal(payload)
		if err != nil {
			return response, ErrInvalidInput
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint+path, bytes.NewReader(body))
	if err != nil {
		return response, ErrInvalidInput
	}
	req.Header.Set("Authorization", "Bearer "+credential.Token)
	req.Header.Set("User-Agent", domesticUserAgent)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	data, status, err := client.roundTrip(req, credential)
	if err != nil {
		return response, err
	}
	if json.Unmarshal(data, &response) != nil {
		return response, providerFailure(credential, "", "invalid Cloud API response")
	}
	if status == http.StatusNotFound && method == http.MethodGet && response.Error != nil && response.Error.Code == "not_found" {
		return response, nil
	}
	if status < 200 || status >= 300 || response.Error != nil {
		detail := "unexpected Cloud API response"
		if response.Error != nil {
			detail = response.Error.Message
		}
		return response, providerFailure(credential, strconv.Itoa(status), detail)
	}
	return response, nil
}
