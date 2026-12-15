package cloudflaredns

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	route53APIVersion = "2013-04-01"
	route53Region     = "us-east-1"
	route53Service    = "route53"
)

// ==================== AWS Route 53 (Native SigV4) ====================

type route53HostedZonesByName struct {
	HostedZones []struct {
		ID   string `xml:"Id"`
		Name string `xml:"Name"`
	} `xml:"HostedZones>HostedZone"`
}

type route53RRSetList struct {
	ResourceRecordSets []struct {
		Name            string `xml:"Name"`
		Type            string `xml:"Type"`
		TTL             uint32 `xml:"TTL"`
		ResourceRecords []struct {
			Value string `xml:"Value"`
		} `xml:"ResourceRecords>ResourceRecord"`
	} `xml:"ResourceRecordSets>ResourceRecordSet"`
}

type route53ErrorResponse struct {
	Error struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	} `xml:"Error"`
}

func (client *providerDNSClient) route53Ensure(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	zoneID, err := client.route53ResolveZoneID(ctx, credential, zone)
	if err != nil {
		return "", err
	}
	fqdn := fullRecordName(zone, record.Name) + "."
	existing, ttl, err := client.route53GetValues(ctx, credential, zoneID, fqdn, record.Type)
	if err != nil {
		return "", err
	}
	_ = ttl
	wantedValue := route53FormatValue(record.Type, record.Content)
	if record.Type == "TXT" {
		for _, item := range existing {
			if sameRecordContent("TXT", route53UnquoteTXT(item), record.Content) {
				return domesticOutcomeUnchanged, nil
			}
		}
		merged := append([]string(nil), existing...)
		merged = append(merged, wantedValue)
		if err := client.route53ChangeRRSet(ctx, credential, zoneID, "UPSERT", fqdn, record.Type, record.TTL, merged); err != nil {
			return "", err
		}
		if len(existing) == 0 {
			return domesticOutcomeCreated, nil
		}
		return domesticOutcomeUpdated, nil
	}
	if len(existing) == 1 && sameRecordContent(record.Type, existing[0], record.Content) {
		return domesticOutcomeUnchanged, nil
	}
	if err := client.route53ChangeRRSet(ctx, credential, zoneID, "UPSERT", fqdn, record.Type, record.TTL, []string{wantedValue}); err != nil {
		return "", err
	}
	if len(existing) == 0 {
		return domesticOutcomeCreated, nil
	}
	return domesticOutcomeUpdated, nil
}

func (client *providerDNSClient) route53Delete(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	zoneID, err := client.route53ResolveZoneID(ctx, credential, zone)
	if err != nil {
		return "", err
	}
	fqdn := fullRecordName(zone, record.Name) + "."
	existing, existingTTL, err := client.route53GetValues(ctx, credential, zoneID, fqdn, "TXT")
	if err != nil {
		return "", err
	}
	if len(existing) == 0 {
		return domesticOutcomeAbsent, nil
	}
	remaining := make([]string, 0, len(existing))
	matched := false
	for _, item := range existing {
		if sameRecordContent("TXT", route53UnquoteTXT(item), record.Content) {
			matched = true
			continue
		}
		remaining = append(remaining, item)
	}
	if !matched {
		return domesticOutcomeAbsent, nil
	}
	if existingTTL == 0 {
		existingTTL = 60
	}
	if len(remaining) == 0 {
		if err := client.route53ChangeRRSet(ctx, credential, zoneID, "DELETE", fqdn, "TXT", existingTTL, existing); err != nil {
			return "", err
		}
		return domesticOutcomeDeleted, nil
	}
	if err := client.route53ChangeRRSet(ctx, credential, zoneID, "UPSERT", fqdn, "TXT", existingTTL, remaining); err != nil {
		return "", err
	}
	return domesticOutcomeDeleted, nil
}

func (client *providerDNSClient) route53ResolveZoneID(ctx context.Context, credential providerCredential, zone string) (string, error) {
	if trimmed := strings.TrimPrefix(strings.TrimSpace(credential.HostedZoneID), "/hostedzone/"); trimmed != "" {
		return trimmed, nil
	}
	query := url.Values{}
	query.Set("dnsname", zone+".")
	query.Set("maxitems", "5")
	body, err := client.route53Call(ctx, credential, http.MethodGet, "/"+route53APIVersion+"/hostedzonesbyname", query, nil)
	if err != nil {
		return "", err
	}
	var parsed route53HostedZonesByName
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return "", providerFailure(credential, "", "hosted zone response is invalid")
	}
	want := strings.ToLower(zone) + "."
	for _, item := range parsed.HostedZones {
		if strings.EqualFold(strings.TrimSpace(item.Name), want) {
			id := strings.TrimPrefix(strings.TrimSpace(item.ID), "/hostedzone/")
			if id != "" {
				return id, nil
			}
		}
	}
	return "", providerFailure(credential, "NoSuchHostedZone", "hosted zone not found for "+zone)
}

func (client *providerDNSClient) route53GetValues(ctx context.Context, credential providerCredential, zoneID, fqdn, recordType string) ([]string, uint32, error) {
	query := url.Values{}
	query.Set("name", fqdn)
	query.Set("type", recordType)
	query.Set("maxitems", "10")
	body, err := client.route53Call(ctx, credential, http.MethodGet, "/"+route53APIVersion+"/hostedzone/"+url.PathEscape(zoneID)+"/rrset", query, nil)
	if err != nil {
		return nil, 0, err
	}
	var parsed route53RRSetList
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return nil, 0, providerFailure(credential, "", "record set list is invalid")
	}
	for _, rrset := range parsed.ResourceRecordSets {
		if strings.EqualFold(strings.TrimSpace(rrset.Name), fqdn) && strings.EqualFold(strings.TrimSpace(rrset.Type), recordType) {
			values := make([]string, 0, len(rrset.ResourceRecords))
			for _, rr := range rrset.ResourceRecords {
				values = append(values, rr.Value)
			}
			return values, rrset.TTL, nil
		}
	}
	return nil, 0, nil
}

func (client *providerDNSClient) route53ChangeRRSet(ctx context.Context, credential providerCredential, zoneID, action, fqdn, recordType string, ttl uint32, values []string) error {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	buf.WriteString(`<ChangeResourceRecordSetsRequest xmlns="https://route53.amazonaws.com/doc/2013-04-01/"><ChangeBatch><Changes><Change>`)
	buf.WriteString(`<Action>`)
	_ = xml.EscapeText(&buf, []byte(action))
	buf.WriteString(`</Action><ResourceRecordSet><Name>`)
	_ = xml.EscapeText(&buf, []byte(fqdn))
	buf.WriteString(`</Name><Type>`)
	_ = xml.EscapeText(&buf, []byte(recordType))
	buf.WriteString(`</Type><TTL>`)
	buf.WriteString(strconv.FormatUint(uint64(ttl), 10))
	buf.WriteString(`</TTL><ResourceRecords>`)
	for _, value := range values {
		buf.WriteString(`<ResourceRecord><Value>`)
		_ = xml.EscapeText(&buf, []byte(value))
		buf.WriteString(`</Value></ResourceRecord>`)
	}
	buf.WriteString(`</ResourceRecords></ResourceRecordSet></Change></Changes></ChangeBatch></ChangeResourceRecordSetsRequest>`)
	_, err := client.route53Call(ctx, credential, http.MethodPost, "/"+route53APIVersion+"/hostedzone/"+url.PathEscape(zoneID)+"/rrset", nil, buf.Bytes())
	return err
}

func (client *providerDNSClient) route53Call(ctx context.Context, credential providerCredential, method, path string, query url.Values, body []byte) ([]byte, error) {
	endpoint, host, err := client.resolve(ProviderRoute53)
	if err != nil {
		return nil, err
	}
	canonicalQuery := awsCanonicalQuery(query)
	targetURL := endpoint + path
	if canonicalQuery != "" {
		targetURL += "?" + canonicalQuery
	}
	request, err := http.NewRequestWithContext(ctx, method, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, ErrInvalidInput
	}
	now := client.current().UTC()
	amzDate := now.Format("20060102T150405Z")
	payloadHash := sha256Hex(body)
	request.Host = host
	request.Header.Set("Host", host)
	request.Header.Set("X-Amz-Date", amzDate)
	request.Header.Set("X-Amz-Content-Sha256", payloadHash)
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/xml")
	}
	request.Header.Set("User-Agent", domesticUserAgent)
	request.Header.Set("Authorization", awsSigV4Authorization(
		credential.AccessKeyID,
		credential.SecretAccessKey,
		now,
		route53Region,
		route53Service,
		method,
		path,
		canonicalQuery,
		host,
		payloadHash,
	))
	responseBody, status, err := client.roundTrip(request, credential)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		var parsed route53ErrorResponse
		_ = xml.Unmarshal(responseBody, &parsed)
		detail := parsed.Error.Message
		if detail == "" {
			detail = "HTTP " + strconv.Itoa(status)
		}
		return nil, providerFailure(credential, parsed.Error.Code, detail)
	}
	return responseBody, nil
}

func awsSigV4Authorization(accessKeyID, secretAccessKey string, now time.Time, region, service, method, canonicalURI, canonicalQuery, host, payloadHash string) string {
	amzDate := now.UTC().Format("20060102T150405Z")
	dateStamp := now.UTC().Format("20060102")
	canonicalHeaders := "host:" + host + "\nx-amz-content-sha256:" + payloadHash + "\nx-amz-date:" + amzDate + "\n"
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := method + "\n" + canonicalURI + "\n" + canonicalQuery + "\n" + canonicalHeaders + "\n" + signedHeaders + "\n" + payloadHash
	scope := dateStamp + "/" + region + "/" + service + "/aws4_request"
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256Hex([]byte(canonicalRequest))
	kDate := hmacSHA256([]byte("AWS4"+secretAccessKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))
	return fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", accessKeyID, scope, signedHeaders, signature)
}

func awsCanonicalQuery(query url.Values) string {
	if len(query) == 0 {
		return ""
	}
	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		values := append([]string(nil), query[k]...)
		sort.Strings(values)
		for _, v := range values {
			parts = append(parts, awsURIEncode(k)+"="+awsURIEncode(v))
		}
	}
	return strings.Join(parts, "&")
}

func awsURIEncode(value string) string {
	escaped := url.QueryEscape(value)
	escaped = strings.ReplaceAll(escaped, "+", "%20")
	escaped = strings.ReplaceAll(escaped, "*", "%2A")
	escaped = strings.ReplaceAll(escaped, "%7E", "~")
	return escaped
}

func route53FormatValue(recordType, content string) string {
	if recordType != "TXT" {
		return content
	}
	raw := canonicalTXT(content)
	escaped := strings.ReplaceAll(raw, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	if len(escaped) <= 255 {
		return `"` + escaped + `"`
	}
	var chunks []string
	for len(escaped) > 0 {
		n := min(len(escaped), 255)
		chunks = append(chunks, `"`+escaped[:n]+`"`)
		escaped = escaped[n:]
	}
	return strings.Join(chunks, " ")
}

func route53UnquoteTXT(value string) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) < 2 || trimmed[0] != '"' {
		return trimmed
	}
	var out strings.Builder
	inQuote := false
	escaped := false
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if escaped {
			out.WriteByte(c)
			escaped = false
			continue
		}
		if c == '\\' && inQuote {
			escaped = true
			continue
		}
		if c == '"' {
			inQuote = !inQuote
			continue
		}
		if inQuote {
			out.WriteByte(c)
		}
	}
	return out.String()
}

// ==================== DigitalOcean DNS REST API v2 ====================

func (client *providerDNSClient) digitalOceanEnsure(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	found, err := client.digitalOceanList(ctx, credential, zone, record)
	if err != nil {
		return "", err
	}
	if matchingContent(found, record) {
		return domesticOutcomeUnchanged, nil
	}
	payload := map[string]any{
		"type": record.Type,
		"name": record.Name,
		"data": record.Content,
		"ttl":  record.TTL,
	}
	if record.Type != "TXT" && len(found) > 0 {
		if _, err := client.digitalOceanCall(ctx, credential, http.MethodPut, "/v2/domains/"+url.PathEscape(zone)+"/records/"+url.PathEscape(found[0].ID), payload); err != nil {
			return "", err
		}
		return domesticOutcomeUpdated, nil
	}
	if _, err := client.digitalOceanCall(ctx, credential, http.MethodPost, "/v2/domains/"+url.PathEscape(zone)+"/records", payload); err != nil {
		return "", err
	}
	return domesticOutcomeCreated, nil
}

func (client *providerDNSClient) digitalOceanDelete(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	found, err := client.digitalOceanList(ctx, credential, zone, record)
	if err != nil {
		return "", err
	}
	matches := matchingContentRecords(found, record)
	if len(matches) == 0 {
		return domesticOutcomeAbsent, nil
	}
	for _, current := range matches {
		if _, err := client.digitalOceanCall(ctx, credential, http.MethodDelete, "/v2/domains/"+url.PathEscape(zone)+"/records/"+url.PathEscape(current.ID), nil); err != nil {
			return "", err
		}
	}
	return domesticOutcomeDeleted, nil
}

func (client *providerDNSClient) digitalOceanList(ctx context.Context, credential providerCredential, zone string, record domesticRecord) ([]providerRecord, error) {
	fqdn := fullRecordName(zone, record.Name)
	var records []providerRecord
	for page := 1; page <= providerPageLimit; page++ {
		query := url.Values{}
		query.Set("name", fqdn)
		query.Set("type", record.Type)
		query.Set("per_page", "200")
		query.Set("page", strconv.Itoa(page))
		body, err := client.digitalOceanCall(ctx, credential, http.MethodGet, "/v2/domains/"+url.PathEscape(zone)+"/records?"+query.Encode(), nil)
		if err != nil {
			return nil, err
		}
		var envelope struct {
			DomainRecords []struct {
				ID   flexibleString `json:"id"`
				Type string         `json:"type"`
				Name string         `json:"name"`
				Data string         `json:"data"`
			} `json:"domain_records"`
			Meta struct {
				Total int `json:"total"`
			} `json:"meta"`
		}
		if json.Unmarshal(body, &envelope) != nil {
			return nil, providerFailure(credential, "", "record list is invalid")
		}
		for _, current := range envelope.DomainRecords {
			if !sameIdentity(current.Type, current.Name, record) {
				continue
			}
			records = append(records, providerRecord{ID: string(current.ID), Type: current.Type, Name: current.Name, Content: current.Data})
		}
		if len(envelope.DomainRecords) < 200 || page*200 >= envelope.Meta.Total {
			break
		}
	}
	return records, nil
}

func (client *providerDNSClient) digitalOceanCall(ctx context.Context, credential providerCredential, method, path string, payload any) ([]byte, error) {
	endpoint, _, err := client.resolve(ProviderDigitalOcean)
	if err != nil {
		return nil, err
	}
	var rawBody []byte
	if payload != nil {
		rawBody, err = json.Marshal(payload)
		if err != nil {
			return nil, ErrInvalidInput
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint+path, bytes.NewReader(rawBody))
	if err != nil {
		return nil, ErrInvalidInput
	}
	request.Header.Set("Authorization", "Bearer "+credential.Token)
	request.Header.Set("Accept", "application/json")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("User-Agent", domesticUserAgent)
	body, status, err := client.roundTrip(request, credential)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		var failure struct {
			ID      string `json:"id"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &failure)
		if failure.Message == "" {
			failure.Message = "HTTP " + strconv.Itoa(status)
		}
		return nil, providerFailure(credential, failure.ID, failure.Message)
	}
	return body, nil
}

// ==================== Hetzner DNS REST API ====================

func (client *providerDNSClient) hetznerEnsure(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	zoneID, err := client.hetznerZoneID(ctx, credential, zone)
	if err != nil {
		return "", err
	}
	found, err := client.hetznerList(ctx, credential, zoneID, record)
	if err != nil {
		return "", err
	}
	if matchingContent(found, record) {
		return domesticOutcomeUnchanged, nil
	}
	payload := map[string]any{
		"zone_id": zoneID,
		"type":    record.Type,
		"name":    record.Name,
		"value":   record.Content,
		"ttl":     record.TTL,
	}
	if record.Type != "TXT" && len(found) > 0 {
		if _, err := client.hetznerCall(ctx, credential, http.MethodPut, "/api/v1/records/"+url.PathEscape(found[0].ID), payload); err != nil {
			return "", err
		}
		return domesticOutcomeUpdated, nil
	}
	if _, err := client.hetznerCall(ctx, credential, http.MethodPost, "/api/v1/records", payload); err != nil {
		return "", err
	}
	return domesticOutcomeCreated, nil
}

func (client *providerDNSClient) hetznerDelete(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	zoneID, err := client.hetznerZoneID(ctx, credential, zone)
	if err != nil {
		return "", err
	}
	found, err := client.hetznerList(ctx, credential, zoneID, record)
	if err != nil {
		return "", err
	}
	matches := matchingContentRecords(found, record)
	if len(matches) == 0 {
		return domesticOutcomeAbsent, nil
	}
	for _, current := range matches {
		if _, err := client.hetznerCall(ctx, credential, http.MethodDelete, "/api/v1/records/"+url.PathEscape(current.ID), nil); err != nil {
			return "", err
		}
	}
	return domesticOutcomeDeleted, nil
}

func (client *providerDNSClient) hetznerZoneID(ctx context.Context, credential providerCredential, zone string) (string, error) {
	query := url.Values{}
	query.Set("name", zone)
	body, err := client.hetznerCall(ctx, credential, http.MethodGet, "/api/v1/zones?"+query.Encode(), nil)
	if err != nil {
		return "", err
	}
	var envelope struct {
		Zones []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"zones"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return "", providerFailure(credential, "", "zone list is invalid")
	}
	for _, item := range envelope.Zones {
		if strings.EqualFold(strings.TrimSuffix(strings.TrimSpace(item.Name), "."), zone) && strings.TrimSpace(item.ID) != "" {
			return strings.TrimSpace(item.ID), nil
		}
	}
	return "", providerFailure(credential, "zone_not_found", "zone not found for "+zone)
}

func (client *providerDNSClient) hetznerList(ctx context.Context, credential providerCredential, zoneID string, record domesticRecord) ([]providerRecord, error) {
	query := url.Values{}
	query.Set("zone_id", zoneID)
	body, err := client.hetznerCall(ctx, credential, http.MethodGet, "/api/v1/records?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Records []struct {
			ID    flexibleString `json:"id"`
			Type  string         `json:"type"`
			Name  string         `json:"name"`
			Value string         `json:"value"`
		} `json:"records"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return nil, providerFailure(credential, "", "record list is invalid")
	}
	var records []providerRecord
	for _, current := range envelope.Records {
		if !sameIdentity(current.Type, current.Name, record) {
			continue
		}
		records = append(records, providerRecord{ID: string(current.ID), Type: current.Type, Name: current.Name, Content: current.Value})
	}
	return records, nil
}

func (client *providerDNSClient) hetznerCall(ctx context.Context, credential providerCredential, method, path string, payload any) ([]byte, error) {
	endpoint, _, err := client.resolve(ProviderHetzner)
	if err != nil {
		return nil, err
	}
	var rawBody []byte
	if payload != nil {
		rawBody, err = json.Marshal(payload)
		if err != nil {
			return nil, ErrInvalidInput
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint+path, bytes.NewReader(rawBody))
	if err != nil {
		return nil, ErrInvalidInput
	}
	request.Header.Set("Auth-API-Token", credential.Token)
	request.Header.Set("Accept", "application/json")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("User-Agent", domesticUserAgent)
	body, status, err := client.roundTrip(request, credential)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		var failure struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &failure)
		detail := failure.Error.Message
		if detail == "" {
			detail = failure.Message
		}
		if detail == "" {
			detail = "HTTP " + strconv.Itoa(status)
		}
		return nil, providerFailure(credential, strconv.Itoa(status), detail)
	}
	return body, nil
}

// ==================== Porkbun JSON API v3 ====================

func porkbunSubdomain(relative string) string {
	if relative == "@" {
		return ""
	}
	return relative
}

func (client *providerDNSClient) porkbunEnsure(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	found, err := client.porkbunList(ctx, credential, zone, record)
	if err != nil {
		return "", err
	}
	if matchingContent(found, record) {
		return domesticOutcomeUnchanged, nil
	}
	payload := map[string]any{
		"apikey":       credential.APIKey,
		"secretapikey": credential.SecretAPIKey,
		"name":         porkbunSubdomain(record.Name),
		"type":         record.Type,
		"content":      record.Content,
		"ttl":          strconv.FormatUint(uint64(record.TTL), 10),
	}
	if record.Type != "TXT" && len(found) > 0 {
		if _, err := client.porkbunCall(ctx, credential, "/api/json/v3/dns/edit/"+url.PathEscape(zone)+"/"+url.PathEscape(found[0].ID), payload); err != nil {
			return "", err
		}
		return domesticOutcomeUpdated, nil
	}
	if _, err := client.porkbunCall(ctx, credential, "/api/json/v3/dns/create/"+url.PathEscape(zone), payload); err != nil {
		return "", err
	}
	return domesticOutcomeCreated, nil
}

func (client *providerDNSClient) porkbunDelete(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	found, err := client.porkbunList(ctx, credential, zone, record)
	if err != nil {
		return "", err
	}
	matches := matchingContentRecords(found, record)
	if len(matches) == 0 {
		return domesticOutcomeAbsent, nil
	}
	for _, current := range matches {
		payload := map[string]any{
			"apikey":       credential.APIKey,
			"secretapikey": credential.SecretAPIKey,
		}
		if _, err := client.porkbunCall(ctx, credential, "/api/json/v3/dns/delete/"+url.PathEscape(zone)+"/"+url.PathEscape(current.ID), payload); err != nil {
			return "", err
		}
	}
	return domesticOutcomeDeleted, nil
}

func (client *providerDNSClient) porkbunList(ctx context.Context, credential providerCredential, zone string, record domesticRecord) ([]providerRecord, error) {
	path := "/api/json/v3/dns/retrieveByNameType/" + url.PathEscape(zone) + "/" + url.PathEscape(record.Type)
	if sub := porkbunSubdomain(record.Name); sub != "" {
		path += "/" + url.PathEscape(sub)
	}
	body, err := client.porkbunCall(ctx, credential, path, map[string]any{
		"apikey":       credential.APIKey,
		"secretapikey": credential.SecretAPIKey,
	})
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Records []struct {
			ID      flexibleString `json:"id"`
			Name    string         `json:"name"`
			Type    string         `json:"type"`
			Content string         `json:"content"`
		} `json:"records"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return nil, providerFailure(credential, "", "record list is invalid")
	}
	wantFQDN := fullRecordName(zone, record.Name)
	var records []providerRecord
	for _, current := range envelope.Records {
		if !strings.EqualFold(current.Type, record.Type) {
			continue
		}
		name := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(current.Name), "."))
		if name != wantFQDN && !strings.EqualFold(name, record.Name) {
			continue
		}
		records = append(records, providerRecord{ID: string(current.ID), Type: current.Type, Name: record.Name, Content: current.Content})
	}
	return records, nil
}

func (client *providerDNSClient) porkbunCall(ctx context.Context, credential providerCredential, path string, payload any) ([]byte, error) {
	endpoint, _, err := client.resolve(ProviderPorkbun)
	if err != nil {
		return nil, err
	}
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return nil, ErrInvalidInput
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+path, bytes.NewReader(rawBody))
	if err != nil {
		return nil, ErrInvalidInput
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", domesticUserAgent)
	body, status, err := client.roundTrip(request, credential)
	if err != nil {
		return nil, err
	}
	var statusOnly struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &statusOnly)
	if status < 200 || status >= 300 || !strings.EqualFold(statusOnly.Status, "SUCCESS") {
		detail := statusOnly.Message
		if detail == "" {
			detail = "HTTP " + strconv.Itoa(status)
		}
		return nil, providerFailure(credential, statusOnly.Status, detail)
	}
	return body, nil
}

// ==================== SSRF-Guarded Generic Webhook ====================

func (client *providerDNSClient) webhookEnsure(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	return client.webhookCall(ctx, credential, "ensure", zone, record, domesticOutcomeUpdated)
}

func (client *providerDNSClient) webhookDelete(ctx context.Context, credential providerCredential, zone string, record domesticRecord) (string, error) {
	return client.webhookCall(ctx, credential, "delete", zone, record, domesticOutcomeDeleted)
}

func (client *providerDNSClient) webhookCall(ctx context.Context, credential providerCredential, action, zone string, record domesticRecord, defaultOutcome string) (string, error) {
	targetRaw := credential.WebhookURL
	allowTestHTTP := false
	if client != nil && client.bases != nil {
		if override := strings.TrimSpace(client.bases[ProviderWebhook]); override != "" {
			targetRaw = override
			allowTestHTTP = true
		}
	}
	parsed, err := validateWebhookURL(targetRaw, allowTestHTTP)
	if err != nil {
		return "", ErrInvalidInput
	}
	payload := struct {
		Action  string `json:"action"`
		Zone    string `json:"zone"`
		FQDN    string `json:"fqdn"`
		Name    string `json:"name"`
		Type    string `json:"type"`
		Content string `json:"content"`
		TTL     uint32 `json:"ttl,omitempty"`
	}{
		Action:  action,
		Zone:    zone,
		FQDN:    fullRecordName(zone, record.Name),
		Name:    record.Name,
		Type:    record.Type,
		Content: record.Content,
		TTL:     record.TTL,
	}
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return "", ErrInvalidInput
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, parsed.String(), bytes.NewReader(rawBody))
	if err != nil {
		return "", ErrInvalidInput
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", domesticUserAgent)
	if credential.WebhookSecret != "" {
		request.Header.Set("Authorization", "Bearer "+credential.WebhookSecret)
		request.Header.Set("X-NRE-Webhook-Signature", "sha256="+hex.EncodeToString(hmacSHA256([]byte(credential.WebhookSecret), string(rawBody))))
	}
	httpClient := client.httpClient
	if !allowTestHTTP {
		httpClient = client.webhookHTTPClient()
	}
	body, status, err := roundTripWithClient(httpClient, request, credential)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		var failure struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &failure)
		detail := failure.Error
		if detail == "" {
			detail = failure.Message
		}
		if detail == "" {
			detail = "HTTP " + strconv.Itoa(status)
		}
		return "", providerFailure(credential, strconv.Itoa(status), detail)
	}
	var outcomeBody struct {
		Outcome string `json:"outcome"`
	}
	if len(bytes.TrimSpace(body)) > 0 && json.Unmarshal(body, &outcomeBody) == nil {
		switch outcomeBody.Outcome {
		case domesticOutcomeCreated, domesticOutcomeUpdated, domesticOutcomeUnchanged, domesticOutcomeDeleted, domesticOutcomeAbsent:
			return outcomeBody.Outcome, nil
		}
	}
	return defaultOutcome, nil
}

var errSSRFBlocked = errors.New("webhook target resolved to a disallowed address")

type webhookIPLookupFunc func(ctx context.Context, host string) ([]net.IPAddr, error)
type webhookDialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

func (client *providerDNSClient) webhookHTTPClient() *http.Client {
	if client == nil {
		return newSSRFGuardedWebhookClient()
	}
	client.webhookOnce.Do(func() {
		if client.webhookClient == nil {
			client.webhookClient = newSSRFGuardedWebhookClient()
		}
	})
	return client.webhookClient
}

func newSSRFGuardedWebhookClient() *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return newSSRFGuardedWebhookClientWithDeps(net.DefaultResolver.LookupIPAddr, dialer.DialContext)
}

func newSSRFGuardedWebhookClientWithDeps(lookup webhookIPLookupFunc, dial webhookDialFunc) *http.Client {
	transport := &http.Transport{
		Proxy:               nil,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, errSSRFBlocked
			}
			normalizedHost := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
			if isDisallowedWebhookHost(normalizedHost) {
				return nil, errSSRFBlocked
			}
			ips, err := lookup(ctx, normalizedHost)
			if err != nil || len(ips) == 0 {
				return nil, errSSRFBlocked
			}
			for _, ip := range ips {
				if isDisallowedWebhookIP(ip.IP) {
					return nil, errSSRFBlocked
				}
			}
			var lastErr error
			for _, ip := range ips {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return nil, ctxErr
				}
				conn, dialErr := dial(ctx, network, net.JoinHostPort(ip.IP.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, errSSRFBlocked
		},
	}
	return &http.Client{
		Timeout:   20 * time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
