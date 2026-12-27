package cloudflaredns

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const volcengineJSON = "application/json; charset=UTF-8"

type volcengineZone struct {
	ZID                              int64
	ZoneName, TradeCode, ProjectName string
}

// The public DNS plans have different lower bounds, including 600s on free zones.
func (z volcengineZone) ttl(requested uint32) uint32 {
	switch z.TradeCode {
	case "free_inner":
		return max(requested, 600)
	case "professional_inner":
		return max(requested, 300)
	case "enterprise_inner":
		return max(requested, 60)
	}
	return requested
}

func (client *providerDNSClient) volcengineEnsure(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	z, found, err := client.volcengineList(ctx, credential, zone, record)
	if err != nil {
		return "", err
	}
	if matchingContent(found, record) {
		return domesticOutcomeUnchanged, nil
	}
	payload := map[string]any{
		"Host": record.Name, "Line": "default", "Type": record.Type,
		"Value": record.Content, "TTL": z.ttl(record.TTL),
	}
	action, outcome := "CreateRecord", domesticOutcomeCreated
	if record.Type != "TXT" && len(found) > 0 {
		action, outcome = "UpdateRecord", domesticOutcomeUpdated
		payload["RecordID"] = found[0].ID
		if z.ProjectName != "" {
			payload["ProjectName"] = z.ProjectName
		}
	} else {
		payload["ZID"] = z.ZID
	}
	var result struct{ RecordID string }
	if err := client.volcengineCall(ctx, credential, action, nil, payload, &result); err != nil {
		return "", err
	}
	if result.RecordID == "" {
		return "", providerFailure(credential, "", "missing record ID")
	}
	return outcome, nil
}

func (client *providerDNSClient) volcengineDelete(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	z, found, err := client.volcengineList(ctx, credential, zone, record)
	if err != nil {
		return "", err
	}
	matches := matchingContentRecords(found, record)
	if len(matches) == 0 {
		return domesticOutcomeAbsent, nil
	}
	for _, current := range matches {
		payload := map[string]any{"RecordID": current.ID}
		if z.ProjectName != "" {
			payload["ProjectName"] = z.ProjectName
		}
		if err := client.volcengineCall(ctx, credential, "DeleteRecord", nil, payload, nil); err != nil {
			return "", err
		}
	}
	return domesticOutcomeDeleted, nil
}

func (client *providerDNSClient) volcengineList(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (volcengineZone, []providerRecord, error) {
	var zones struct{ Zones []volcengineZone }
	query := url.Values{"Key": {zone}, "SearchMode": {"exact"}}
	if err := client.volcengineCall(ctx, credential, "ListZones", query, nil, &zones); err != nil {
		return volcengineZone{}, nil, err
	}
	if len(zones.Zones) != 1 || zones.Zones[0].ZID <= 0 || !strings.EqualFold(strings.TrimSuffix(zones.Zones[0].ZoneName, "."), zone) {
		return volcengineZone{}, nil, providerFailure(credential, "", "expected one matching public DNS zone")
	}
	z := zones.Zones[0]
	query = url.Values{
		"ZID": {strconv.FormatInt(z.ZID, 10)}, "Host": {record.Name}, "Type": {record.Type},
		"Line": {"default"}, "SearchMode": {"exact"}, "PageSize": {"100"},
	}
	var found []providerRecord
	seen := 0
	for page := 1; page <= providerPageLimit; page++ {
		query.Set("PageNumber", strconv.Itoa(page))
		var result struct {
			TotalCount *int
			Records    []struct{ RecordID, Host, Type, Line, Value string }
		}
		if err := client.volcengineCall(ctx, credential, "ListRecords", query, nil, &result); err != nil {
			return z, nil, err
		}
		seen += len(result.Records)
		if result.TotalCount == nil || seen > *result.TotalCount || (seen < *result.TotalCount && len(result.Records) == 0) {
			return z, nil, providerFailure(credential, "", "inconsistent record list")
		}
		for _, item := range result.Records {
			if item.RecordID == "" || item.Type == "" || item.Host == "" || item.Line == "" || item.Value == "" {
				return z, nil, providerFailure(credential, "", "incomplete DNS record")
			}
			if item.Line == "default" && sameIdentity(item.Type, item.Host, record) {
				found = append(found, providerRecord{ID: item.RecordID, Type: item.Type, Name: item.Host, Content: item.Value, Line: item.Line})
			}
		}
		if seen == *result.TotalCount {
			return z, found, nil
		}
	}
	return z, nil, providerFailure(credential, "", "record page limit exceeded")
}

func (client *providerDNSClient) volcengineCall(ctx context.Context, credential providerCredential, action string, query url.Values, payload, result any) error {
	endpoint, host, err := client.resolve(ProviderVolcengine)
	if err != nil {
		return err
	}
	method := http.MethodGet
	var body []byte
	if payload != nil {
		method = http.MethodPost
		body, err = json.Marshal(payload)
		if err != nil {
			return ErrInvalidInput
		}
	}
	if query == nil {
		query = url.Values{}
	}
	query.Set("Action", action)
	query.Set("Version", "2018-08-01")
	canonicalQuery := strings.ReplaceAll(query.Encode(), "+", "%20")
	req, err := http.NewRequestWithContext(ctx, method, endpoint+"/?"+canonicalQuery, bytes.NewReader(body))
	if err != nil {
		return ErrInvalidInput
	}
	if payload != nil {
		req.Header.Set("Content-Type", volcengineJSON)
	}
	timestamp := client.current().UTC().Format("20060102T150405Z")
	digest := sha256Hex(body)
	req.Header.Set("User-Agent", domesticUserAgent)
	req.Header.Set("X-Date", timestamp)
	req.Header.Set("X-Content-Sha256", digest)
	req.Header.Set("Authorization", volcengineAuthorization(credential, method, host, canonicalQuery, timestamp, digest))
	data, status, err := client.roundTrip(req, credential)
	if err != nil {
		return err
	}
	var response struct {
		ResponseMetadata struct {
			Action string
			Error  *struct{ Code, Message string }
		}
		Result json.RawMessage
	}
	if json.Unmarshal(data, &response) != nil {
		return providerFailure(credential, "", "invalid DNS response")
	}
	if failure := response.ResponseMetadata.Error; failure != nil {
		return providerFailure(credential, redactText(failure.Code, credential.secretValues()), failure.Message)
	}
	if status < 200 || status >= 300 || response.ResponseMetadata.Action != action {
		return providerFailure(credential, strconv.Itoa(status), "unexpected DNS response")
	}
	if result != nil && json.Unmarshal(response.Result, result) != nil {
		return providerFailure(credential, "", "invalid DNS result")
	}
	return nil
}

func volcengineAuthorization(credential providerCredential, method, host, query, timestamp, digest string) string {
	signed := "host;x-content-sha256;x-date"
	headers := "host:" + host + "\nx-content-sha256:" + digest + "\nx-date:" + timestamp + "\n"
	if method == http.MethodPost {
		signed = "content-type;" + signed
		headers = "content-type:" + volcengineJSON + "\n" + headers
	}
	canonical := strings.Join([]string{method, "/", query, headers, signed, digest}, "\n")
	date := timestamp[:8]
	scope := date + "/cn-beijing/dns/request"
	toSign := "HMAC-SHA256\n" + timestamp + "\n" + scope + "\n" + sha256Hex([]byte(canonical))
	key := []byte(credential.SecretAccessKey)
	for _, part := range []string{date, "cn-beijing", "dns", "request"} {
		key = hmacSHA256(key, part)
	}
	return "HMAC-SHA256 Credential=" + credential.AccessKeyID + "/" + scope + ", SignedHeaders=" + signed + ", Signature=" + hex.EncodeToString(hmacSHA256(key, toSign))
}
