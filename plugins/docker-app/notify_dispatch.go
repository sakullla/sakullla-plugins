package dockerapp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	notifyQueueCapacity       = 64
	notifyWorkerCount         = 2
	notifyRequestTimeout      = 8 * time.Second
	notifyRetryBackoff        = 1500 * time.Millisecond
	maxNotifyResponseBytes    = 16 << 10 // 16 KiB
	maxNotifyTrackedCooldowns = 2048
	TaskKindNotificationSend  = "notification.send"
)

var (
	notifyHostPathPattern = regexp.MustCompile(`(?m)(^|[\s(:="'])(?:/(?:var|etc|home|root|srv|opt|usr|mnt|media|tmp|run)/[^\s'",;)\]]+)`)
)

// NotifyMessage is one sanitized domain alert queued for multi-channel dispatch.
type NotifyMessage struct {
	Event     string         `json:"event"`
	Severity  string         `json:"severity"` // critical | warning | info | recovery
	Title     string         `json:"title"`
	Message   string         `json:"message"`
	AppID     string         `json:"app_id,omitempty"`
	AppName   string         `json:"app_name,omitempty"`
	AppGroup  string         `json:"app_group,omitempty"`
	AgentID   string         `json:"agent_id,omitempty"`
	Service   string         `json:"service,omitempty"`
	Timestamp string         `json:"timestamp"`
	Details   map[string]any `json:"details,omitempty"`
}

// NotifyTestResult reports the outcome of a synchronous channel test delivery.
type NotifyTestResult struct {
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code,omitempty"`
	LatencyMs  int64  `json:"latency_ms,omitempty"`
	Error      string `json:"error,omitempty"`
}

func scrubNotificationText(raw string, maxRunes int) string {
	cleaned := sanitizeBoundedText(raw, maxRunes)
	cleaned = notifyHostPathPattern.ReplaceAllString(cleaned, "${1}[path]")
	return truncateRunes(cleaned, maxRunes)
}

func sanitizeNotifyMessage(msg NotifyMessage, now time.Time) NotifyMessage {
	ts := strings.TrimSpace(msg.Timestamp)
	if ts == "" {
		ts = now.UTC().Format(time.RFC3339)
	}
	sev := strings.ToLower(strings.TrimSpace(msg.Severity))
	switch sev {
	case "critical", "warning", "info", "recovery":
	default:
		sev = "info"
	}
	out := NotifyMessage{
		Event:     strings.ToLower(strings.TrimSpace(msg.Event)),
		Severity:  sev,
		Title:     scrubNotificationText(msg.Title, 140),
		Message:   scrubNotificationText(msg.Message, 600),
		AppID:     sanitizeBoundedText(msg.AppID, 64),
		AppName:   scrubNotificationText(msg.AppName, 80),
		AppGroup:  scrubNotificationText(msg.AppGroup, 48),
		AgentID:   sanitizeBoundedText(msg.AgentID, 64),
		Service:   sanitizeBoundedText(msg.Service, 64),
		Timestamp: ts,
	}
	if len(msg.Details) > 0 {
		redacted, _ := redactMetadataValue(msg.Details, 0).(map[string]any)
		if len(redacted) > 0 {
			for k, v := range redacted {
				if s, ok := v.(string); ok {
					redacted[k] = scrubNotificationText(s, 200)
				}
			}
			out.Details = redacted
		}
	}
	return out
}

func channelMatchesMessage(ch NotificationChannel, msg NotifyMessage) bool {
	if !ch.Enabled {
		return false
	}
	if len(ch.Events) > 0 && !slices.Contains(ch.Events, msg.Event) {
		return false
	}
	switch ch.AppFilterMode {
	case NotifyAppFilterApps:
		if msg.AppID == "" {
			return false
		}
		return slices.Contains(ch.AppIDs, msg.AppID)
	case NotifyAppFilterGroups:
		if msg.AppGroup == "" {
			return false
		}
		return slices.Contains(ch.Groups, msg.AppGroup)
	default:
		return true
	}
}

type notifyJob struct {
	channel NotificationChannel
	message NotifyMessage
}

type notificationDispatcher struct {
	mu           sync.Mutex
	started      bool
	closed       bool
	queue        chan notifyJob
	stopCh       chan struct{}
	wg           sync.WaitGroup
	cooldowns    map[string]time.Time
	now          func() time.Time
	retryBackoff time.Duration
	controller   *Controller
}

func newNotificationDispatcher(controller *Controller, now func() time.Time) *notificationDispatcher {
	if now == nil {
		now = time.Now
	}
	return &notificationDispatcher{
		cooldowns:    map[string]time.Time{},
		now:          now,
		retryBackoff: notifyRetryBackoff,
		controller:   controller,
	}
}

func (d *notificationDispatcher) ensureStartedLocked() bool {
	if d.closed {
		return false
	}
	if d.started {
		return true
	}
	d.queue = make(chan notifyJob, notifyQueueCapacity)
	d.stopCh = make(chan struct{})
	d.started = true
	for i := 0; i < notifyWorkerCount; i++ {
		d.wg.Add(1)
		go d.workerLoop(d.queue, d.stopCh)
	}
	return true
}

func (d *notificationDispatcher) Stop() {
	if d == nil {
		return
	}
	d.mu.Lock()
	if !d.started {
		d.closed = true
		d.mu.Unlock()
		return
	}
	stopCh := d.stopCh
	d.started = false
	d.closed = true
	d.mu.Unlock()

	close(stopCh)
	d.wg.Wait()
}

func (d *notificationDispatcher) ResetLifecycle() {
	if d == nil {
		return
	}
	d.Stop()
	d.mu.Lock()
	d.closed = false
	d.cooldowns = map[string]time.Time{}
	d.mu.Unlock()
}

func (d *notificationDispatcher) shouldEmit(channelID string, cooldownMin int, msg NotifyMessage) bool {
	if cooldownMin <= 0 {
		return true
	}
	now := d.now()
	window := time.Duration(cooldownMin) * time.Minute
	key := channelID + "|" + msg.Event + "|" + msg.Severity + "|" + msg.AppID + "|" + msg.Service + "|" + msg.AgentID

	d.mu.Lock()
	defer d.mu.Unlock()
	if last, exists := d.cooldowns[key]; exists && now.Sub(last) < window {
		return false
	}
	if len(d.cooldowns) >= maxNotifyTrackedCooldowns {
		for k, ts := range d.cooldowns {
			if now.Sub(ts) >= 24*time.Hour {
				delete(d.cooldowns, k)
			}
		}
		if len(d.cooldowns) >= maxNotifyTrackedCooldowns {
			d.cooldowns = map[string]time.Time{}
		}
	}
	d.cooldowns[key] = now
	return true
}

// Enqueue resolves enabled matching channels and pushes delivery jobs onto the
// bounded memory queue without blocking the caller.
func (d *notificationDispatcher) Enqueue(ctx context.Context, msg NotifyMessage) int {
	if d == nil || d.controller == nil || d.controller.notifyStore == nil {
		return 0
	}
	channels, err := d.controller.notifyStore.List(ctx)
	if err != nil || len(channels) == 0 {
		return 0
	}
	cleanMsg := sanitizeNotifyMessage(msg, d.now())

	d.mu.Lock()
	if !d.ensureStartedLocked() {
		d.mu.Unlock()
		return 0
	}
	queue := d.queue
	d.mu.Unlock()

	queued := 0
	for _, ch := range channels {
		if !channelMatchesMessage(ch, cleanMsg) {
			continue
		}
		if !d.shouldEmit(ch.ID, ch.CooldownMinutes, cleanMsg) {
			continue
		}
		select {
		case queue <- notifyJob{channel: ch, message: cleanMsg}:
			queued++
		default:
			// Queue full: drop non-blockingly so core lifecycle operations are never delayed.
		}
	}
	return queued
}

func (d *notificationDispatcher) workerLoop(queue <-chan notifyJob, stopCh <-chan struct{}) {
	defer d.wg.Done()
	for {
		select {
		case <-stopCh:
			return
		case job := <-queue:
			d.deliverWithRetry(job, stopCh)
		}
	}
}

func (d *notificationDispatcher) deliverWithRetry(job notifyJob, stopCh <-chan struct{}) {
	startedAt := d.now()
	ctx, cancel := context.WithTimeout(context.Background(), notifyRequestTimeout)
	mat, err := d.controller.readNotificationCredentials(ctx, job.channel.CredentialsSecret)
	cancel()
	if err != nil {
		d.recordDeliveryActivity(job, startedAt, ActivityStatusFailed, "读取通知渠道凭证失败")
		return
	}

	var lastResult NotifyTestResult
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			backoff := d.retryBackoff
			if backoff <= 0 {
				backoff = notifyRetryBackoff
			}
			timer := time.NewTimer(backoff)
			select {
			case <-stopCh:
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		reqCtx, reqCancel := context.WithTimeout(context.Background(), notifyRequestTimeout)
		lastResult = d.controller.deliverNotificationOnce(reqCtx, job.channel, mat, job.message)
		reqCancel()
		if lastResult.OK {
			d.recordDeliveryActivity(job, startedAt, ActivityStatusSucceeded, "")
			return
		}
		// Never retry SSRF blocks or 4xx client errors.
		if lastResult.StatusCode >= 400 && lastResult.StatusCode < 500 && lastResult.StatusCode != http.StatusTooManyRequests {
			break
		}
		if strings.Contains(strings.ToLower(lastResult.Error), "ssrf") {
			break
		}
	}
	d.recordDeliveryActivity(job, startedAt, ActivityStatusFailed, lastResult.Error)
}

func (d *notificationDispatcher) recordDeliveryActivity(job notifyJob, startedAt time.Time, status, errMsg string) {
	if d.controller == nil || d.controller.asyncJobs == nil {
		return
	}
	finishedAt := d.now()
	summary := fmt.Sprintf("通知发送 [%s] %s", job.channel.Name, job.message.Title)
	if status == ActivityStatusFailed {
		summary = fmt.Sprintf("通知发送失败 [%s] %s", job.channel.Name, job.message.Title)
	}
	d.controller.asyncJobs.RecordSync(context.Background(), ActivityRecord{
		Kind:       TaskKindNotificationSend,
		Source:     ActivitySourceSystem,
		Status:     status,
		Stage:      job.channel.Type,
		AppID:      job.message.AppID,
		AgentID:    job.message.AgentID,
		Summary:    sanitizeBoundedText(summary, MaxActivityTextRunes),
		Error:      sanitizeBoundedText(errMsg, MaxActivityTextRunes),
		StartedAt:  startedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  finishedAt.UTC().Format(time.RFC3339),
		FinishedAt: finishedAt.UTC().Format(time.RFC3339),
	})
}

// ============================================================================
// 8 Channel Adapters & Safe Outbound Delivery
// ============================================================================

func (controller *Controller) notifyHTTPClient(policy SSRFPolicy) *http.Client {
	if controller != nil {
		if policy == SSRFPolicyAllowPrivateLAN && controller.ssrfLANClient != nil {
			return controller.ssrfLANClient
		}
		if policy == SSRFPolicyStrictPublic && controller.ssrfPublicClient != nil {
			return controller.ssrfPublicClient
		}
	}
	return NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  policy,
		Timeout: notifyRequestTimeout,
	})
}

func (controller *Controller) deliverNotificationOnce(ctx context.Context, ch NotificationChannel, mat notificationSecretMaterial, msg NotifyMessage) NotifyTestResult {
	start := time.Now()
	cleanMsg := sanitizeNotifyMessage(msg, start)
	req, err := buildChannelHTTPRequest(ctx, ch, mat, cleanMsg)
	if err != nil {
		return NotifyTestResult{
			OK:        false,
			LatencyMs: time.Since(start).Milliseconds(),
			Error:     sanitizeNotifyDeliveryError(err),
		}
	}
	client := controller.notifyHTTPClient(ch.SSRFPolicy())
	resp, err := client.Do(req)
	if err != nil {
		return NotifyTestResult{
			OK:        false,
			LatencyMs: time.Since(start).Milliseconds(),
			Error:     sanitizeNotifyDeliveryError(err),
		}
	}
	defer resp.Body.Close()
	body, _, _ := ReadBoundedResponseBody(resp.Body, maxNotifyResponseBytes)
	latency := time.Since(start).Milliseconds()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return NotifyTestResult{
			OK:         false,
			StatusCode: resp.StatusCode,
			LatencyMs:  latency,
			Error:      fmt.Sprintf("目标返回状态码 %d", resp.StatusCode),
		}
	}
	// Check logical error codes for Feishu / WeCom / DingTalk / Telegram JSON responses.
	if logicErr := checkChannelResponseBody(ch.Type, body); logicErr != "" {
		return NotifyTestResult{
			OK:         false,
			StatusCode: resp.StatusCode,
			LatencyMs:  latency,
			Error:      logicErr,
		}
	}
	return NotifyTestResult{
		OK:         true,
		StatusCode: resp.StatusCode,
		LatencyMs:  latency,
	}
}

func sanitizeNotifyDeliveryError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, ErrSSRFBlocked) {
		return "目标地址被 SSRF 安全策略拦截（禁止访问环回、链路本地、云元数据或未授权内网地址）"
	}
	if errors.Is(err, ErrSSRFTooManyRedirects) {
		return "目标地址重定向次数超限"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "通知请求超时"
	}
	// Never echo raw URLs (which may contain bot tokens or webhook keys) in error text.
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		if errors.Is(urlErr.Err, ErrSSRFBlocked) {
			return "目标地址被 SSRF 安全策略拦截（禁止访问环回、链路本地、云元数据或未授权内网地址）"
		}
		return sanitizeBoundedText(urlErr.Err.Error(), 180)
	}
	return sanitizeBoundedText(err.Error(), 180)
}

func checkChannelResponseBody(chType string, body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err != nil {
		return ""
	}
	switch chType {
	case NotifyChannelTelegram:
		if okVal, exists := obj["ok"].(bool); exists && !okVal {
			return "Telegram API 返回失败"
		}
	case NotifyChannelFeishu:
		if code, ok := obj["code"].(float64); ok && code != 0 {
			return fmt.Sprintf("飞书机器人返回错误码 %.0f", code)
		}
		if code, ok := obj["StatusCode"].(float64); ok && code != 0 {
			return fmt.Sprintf("飞书机器人返回错误码 %.0f", code)
		}
	case NotifyChannelWeCom, NotifyChannelDingTalk:
		if code, ok := obj["errcode"].(float64); ok && code != 0 {
			return fmt.Sprintf("机器人返回错误码 %.0f", code)
		}
	}
	return ""
}

func formatNotifyPlainText(msg NotifyMessage) string {
	var parts []string
	if msg.Title != "" {
		parts = append(parts, msg.Title)
	}
	if msg.Message != "" {
		parts = append(parts, msg.Message)
	}
	var meta []string
	if msg.AgentID != "" {
		meta = append(meta, "节点: "+msg.AgentID)
	}
	if msg.AppName != "" && msg.AppName != msg.AppID {
		meta = append(meta, fmt.Sprintf("应用: %s (%s)", msg.AppName, msg.AppID))
	} else if msg.AppID != "" {
		meta = append(meta, "应用: "+msg.AppID)
	}
	if msg.Service != "" {
		meta = append(meta, "服务: "+msg.Service)
	}
	if msg.Timestamp != "" {
		meta = append(meta, "时间: "+msg.Timestamp)
	}
	if len(meta) > 0 {
		parts = append(parts, strings.Join(meta, " | "))
	}
	return strings.Join(parts, "\n")
}

func buildChannelHTTPRequest(ctx context.Context, ch NotificationChannel, mat notificationSecretMaterial, msg NotifyMessage) (*http.Request, error) {
	policy := ch.SSRFPolicy()
	plainText := formatNotifyPlainText(msg)

	switch ch.Type {
	case NotifyChannelWebhook:
		target, err := ValidateSSRFURL(mat.WebhookURL, policy)
		if err != nil {
			return nil, err
		}
		method := strings.ToUpper(strings.TrimSpace(ch.Method))
		if method != http.MethodPut {
			method = http.MethodPost
		}
		var payload []byte
		if strings.TrimSpace(ch.BodyTemplate) != "" {
			payload = []byte(renderWebhookTemplate(ch.BodyTemplate, msg))
		} else {
			payload, err = json.Marshal(msg)
			if err != nil {
				return nil, err
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		req.Header.Set("User-Agent", "nre-docker-app")
		if strings.TrimSpace(mat.SigningSecret) != "" {
			mac := hmac.New(sha256.New, []byte(mat.SigningSecret))
			_, _ = mac.Write(payload)
			req.Header.Set("X-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		}
		for k, v := range mat.CustomHeaders {
			hk := http.CanonicalHeaderKey(strings.TrimSpace(k))
			if hk == "" || strings.EqualFold(hk, "Host") || strings.EqualFold(hk, "Content-Length") || strings.ContainsAny(hk+v, "\r\n\x00") {
				continue
			}
			req.Header.Set(hk, strings.TrimSpace(v))
		}
		return req, nil

	case NotifyChannelTelegram:
		token := strings.TrimSpace(mat.BotToken)
		chatID := strings.TrimSpace(ch.ChatID)
		if token == "" || chatID == "" {
			return nil, errors.New("Telegram 需要配置 Bot Token 与 Chat ID")
		}
		base := strings.TrimRight(strings.TrimSpace(ch.ServerURL), "/")
		if base == "" {
			base = "https://api.telegram.org"
		}
		endpoint := base + "/bot" + url.PathEscape(token) + "/sendMessage"
		if _, err := ValidateSSRFURL(endpoint, policy); err != nil {
			return nil, err
		}
		body, _ := json.Marshal(map[string]any{
			"chat_id":                  chatID,
			"text":                     plainText,
			"disable_web_page_preview": true,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		return req, nil

	case NotifyChannelDiscord:
		target, err := ValidateSSRFURL(mat.WebhookURL, policy)
		if err != nil {
			return nil, err
		}
		color := 0x3b82f6
		switch msg.Severity {
		case "critical":
			color = 0xef4444
		case "warning":
			color = 0xf59e0b
		case "recovery":
			color = 0x10b981
		}
		body, _ := json.Marshal(map[string]any{
			"embeds": []map[string]any{{
				"title":       msg.Title,
				"description": plainText,
				"color":       color,
				"timestamp":   msg.Timestamp,
			}},
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		return req, nil

	case NotifyChannelNtfy:
		base := strings.TrimRight(strings.TrimSpace(ch.ServerURL), "/")
		if base == "" {
			base = "https://ntfy.sh"
		}
		topic := strings.Trim(strings.TrimSpace(ch.Topic), "/")
		if topic == "" {
			return nil, errors.New("Ntfy 需要配置 Topic")
		}
		endpoint := base + "/" + url.PathEscape(topic)
		if _, err := ValidateSSRFURL(endpoint, policy); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(plainText))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Title", sanitizeBoundedText(msg.Title, 120))
		priority := "default"
		if msg.Severity == "critical" {
			priority = "high"
		}
		req.Header.Set("Priority", priority)
		if strings.TrimSpace(mat.AuthToken) != "" {
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(mat.AuthToken))
		}
		return req, nil

	case NotifyChannelBark:
		key := strings.TrimSpace(mat.DeviceKey)
		if key == "" {
			return nil, errors.New("Bark 需要配置 Device Key")
		}
		base := strings.TrimRight(strings.TrimSpace(ch.ServerURL), "/")
		if base == "" {
			base = "https://api.day.app"
		}
		endpoint := base + "/push"
		if _, err := ValidateSSRFURL(endpoint, policy); err != nil {
			return nil, err
		}
		body, _ := json.Marshal(map[string]any{
			"device_key": key,
			"title":      msg.Title,
			"body":       plainText,
			"group":      "docker-app",
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		return req, nil

	case NotifyChannelFeishu:
		target, err := ValidateSSRFURL(mat.WebhookURL, policy)
		if err != nil {
			return nil, err
		}
		payloadObj := map[string]any{
			"msg_type": "text",
			"content":  map[string]any{"text": plainText},
		}
		if secret := strings.TrimSpace(mat.SigningSecret); secret != "" {
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			signStr := ts + "\n" + secret
			mac := hmac.New(sha256.New, []byte(signStr))
			payloadObj["timestamp"] = ts
			payloadObj["sign"] = base64.StdEncoding.EncodeToString(mac.Sum(nil))
		}
		body, _ := json.Marshal(payloadObj)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		return req, nil

	case NotifyChannelWeCom:
		target, err := ValidateSSRFURL(mat.WebhookURL, policy)
		if err != nil {
			return nil, err
		}
		body, _ := json.Marshal(map[string]any{
			"msgtype":  "markdown",
			"markdown": map[string]any{"content": "**" + msg.Title + "**\n" + plainText},
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		return req, nil

	case NotifyChannelDingTalk:
		target, err := ValidateSSRFURL(mat.WebhookURL, policy)
		if err != nil {
			return nil, err
		}
		finalURL := target.String()
		if secret := strings.TrimSpace(mat.SigningSecret); secret != "" {
			ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
			mac := hmac.New(sha256.New, []byte(secret))
			_, _ = mac.Write([]byte(ts + "\n" + secret))
			sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
			q := target.Query()
			q.Set("timestamp", ts)
			q.Set("sign", sig)
			target.RawQuery = q.Encode()
			finalURL = target.String()
		}
		body, _ := json.Marshal(map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": plainText},
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, finalURL, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		return req, nil

	default:
		return nil, ErrNotificationInvalid
	}
}

func renderWebhookTemplate(tmpl string, msg NotifyMessage) string {
	isJSON := strings.HasPrefix(strings.TrimSpace(tmpl), "{") || strings.HasPrefix(strings.TrimSpace(tmpl), "[")
	encodeVal := func(v string) string {
		if !isJSON {
			return v
		}
		b, err := json.Marshal(v)
		if err != nil || len(b) < 2 {
			return ""
		}
		return string(b[1 : len(b)-1])
	}
	replacer := strings.NewReplacer(
		"{{event}}", encodeVal(msg.Event),
		"{{severity}}", encodeVal(msg.Severity),
		"{{title}}", encodeVal(msg.Title),
		"{{message}}", encodeVal(msg.Message),
		"{{app_id}}", encodeVal(msg.AppID),
		"{{app_name}}", encodeVal(msg.AppName),
		"{{agent_id}}", encodeVal(msg.AgentID),
		"{{service}}", encodeVal(msg.Service),
		"{{timestamp}}", encodeVal(msg.Timestamp),
	)
	return replacer.Replace(tmpl)
}

// ============================================================================
// Controller Notification Helper Hooks (called by events.go / scheduler.go / migrate_job.go)
// ============================================================================

func (controller *Controller) enrichNotifyAppMeta(ctx context.Context, msg *NotifyMessage) {
	if controller == nil || msg == nil || msg.AppID == "" || controller.appMetaStore == nil {
		return
	}
	if meta, ok, err := controller.appMetaStore.Get(ctx, msg.AppID); err == nil && ok {
		if msg.AppName == "" && meta.DisplayName != "" {
			msg.AppName = meta.DisplayName
		}
		if msg.AppGroup == "" && meta.Group != "" {
			msg.AppGroup = meta.Group
		}
	}
}

// DispatchNotification enriches optional app metadata and enqueues one
// non-blocking notification across matching enabled channels.
func (controller *Controller) DispatchNotification(ctx context.Context, msg NotifyMessage) {
	if controller == nil || controller.notifier == nil {
		return
	}
	controller.enrichNotifyAppMeta(ctx, &msg)
	controller.notifier.Enqueue(ctx, msg)
}

// NotifyMigrationResult emits host event + multi-channel notification for
// cross-node migration completion or failure (used by T3 migrate_job.go).
func (controller *Controller) NotifyMigrationResult(ctx context.Context, appID, sourceAgentID, targetAgentID, targetAppID string, succeeded bool, errMsg string) {
	if controller == nil {
		return
	}
	if succeeded {
		if controller.eventEmitter != nil {
			controller.eventEmitter.Emit(ctx, HostEvent{
				Action:     EventActionMigrationCompleted,
				Result:     HostEventResultSuccess,
				TargetKind: "app",
				TargetID:   appID,
				Metadata: map[string]any{
					"app_id":          appID,
					"target_app_id":   targetAppID,
					"source_agent_id": sourceAgentID,
					"target_agent_id": targetAgentID,
				},
			})
		}
		controller.DispatchNotification(ctx, NotifyMessage{
			Event:    NotifyEventMigrationCompleted,
			Severity: "info",
			Title:    fmt.Sprintf("跨节点迁移完成：%s", appID),
			Message:  fmt.Sprintf("应用 %s 已从节点 %s 迁移至 %s（目标应用：%s）。", appID, sourceAgentID, targetAgentID, targetAppID),
			AppID:    appID,
			AgentID:  targetAgentID,
		})
		return
	}
	if controller.eventEmitter != nil {
		controller.eventEmitter.Emit(ctx, HostEvent{
			Action:     EventActionMigrationFailed,
			Result:     HostEventResultFailure,
			TargetKind: "app",
			TargetID:   appID,
			Metadata: map[string]any{
				"app_id":          appID,
				"target_app_id":   targetAppID,
				"source_agent_id": sourceAgentID,
				"target_agent_id": targetAgentID,
				"error":           errMsg,
			},
		})
	}
	controller.DispatchNotification(ctx, NotifyMessage{
		Event:    NotifyEventMigrationFailed,
		Severity: "critical",
		Title:    fmt.Sprintf("跨节点迁移失败：%s", appID),
		Message:  fmt.Sprintf("应用 %s 迁移至节点 %s 失败：%s", appID, targetAgentID, errMsg),
		AppID:    appID,
		AgentID:  targetAgentID,
	})
}

// ============================================================================
// Notification Channels HTTP API (/api/notifications...)
// ============================================================================

func (controller *Controller) serveNotificationsAPI(writer http.ResponseWriter, request *http.Request, reqPath string) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	if controller.notifyStore == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "通知服务暂不可用"})
		return
	}

	if reqPath == "/api/notifications" {
		switch request.Method {
		case http.MethodGet, http.MethodHead:
			controller.serveNotificationsList(writer, request)
		case http.MethodPost:
			controller.serveNotificationUpsert(writer, request)
		default:
			writer.Header().Set("Allow", "GET, HEAD, POST")
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		}
		return
	}

	if reqPath == "/api/notifications/test" {
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", http.MethodPost)
			writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
			return
		}
		controller.serveNotificationPreSaveTest(writer, request)
		return
	}

	rest, ok := strings.CutPrefix(reqPath, "/api/notifications/")
	if !ok || rest == "" {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "通知路由不存在"})
		return
	}
	rawID, sub, hasSub := strings.Cut(rest, "/")
	channelID, err := url.PathUnescape(rawID)
	if err != nil || !validID(channelID) {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "通知渠道 ID 无效"})
		return
	}

	if hasSub {
		if sub == "test" {
			if request.Method != http.MethodPost {
				writer.Header().Set("Allow", http.MethodPost)
				writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
				return
			}
			controller.serveNotificationSavedTest(writer, request, channelID)
			return
		}
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "通知路由不存在"})
		return
	}

	if request.Method != http.MethodDelete {
		writer.Header().Set("Allow", http.MethodDelete)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	controller.serveNotificationDelete(writer, request, channelID)
}

func (controller *Controller) notificationChannelViews(ctx context.Context) ([]NotificationChannelView, error) {
	items, err := controller.notifyStore.List(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]NotificationChannelView, 0, len(items))
	for _, ch := range items {
		views = append(views, ch.View())
	}
	return views, nil
}

func (controller *Controller) serveNotificationsList(writer http.ResponseWriter, request *http.Request) {
	views, err := controller.notificationChannelViews(request.Context())
	if err != nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "暂时无法读取通知渠道列表"})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Notifications: views})
}

func buildNotificationChannelFromWrite(body NotificationChannelWriteRequest, existing *NotificationChannel) (NotificationChannel, notificationSecretMaterial, error) {
	id := strings.TrimSpace(body.ID)
	if id == "" {
		if existing != nil && existing.ID != "" {
			id = existing.ID
		} else {
			suffix, err := backupS3RandomHex(4)
			if err != nil {
				return NotificationChannel{}, notificationSecretMaterial{}, ErrOperationFailed
			}
			id = "ch-" + suffix
		}
	}
	if !validID(id) {
		return NotificationChannel{}, notificationSecretMaterial{}, fmt.Errorf("%w: id is invalid", ErrNotificationInvalid)
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || !validPlainMetaText(name, MaxNotificationNameRunes) {
		return NotificationChannel{}, notificationSecretMaterial{}, fmt.Errorf("%w: name is invalid", ErrNotificationInvalid)
	}
	chType := strings.ToLower(strings.TrimSpace(body.Type))
	if !validNotificationChannelType(chType) {
		return NotificationChannel{}, notificationSecretMaterial{}, fmt.Errorf("%w: type is invalid", ErrNotificationInvalid)
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	} else if existing != nil {
		enabled = existing.Enabled
	}
	events, err := normalizeNotificationEvents(body.Events)
	if err != nil {
		return NotificationChannel{}, notificationSecretMaterial{}, err
	}
	cooldown := DefaultNotifyCooldownMinutes
	if body.CooldownMinutes != nil {
		cooldown = *body.CooldownMinutes
	} else if existing != nil {
		cooldown = existing.CooldownMinutes
	}
	filterMode := strings.ToLower(strings.TrimSpace(body.AppFilterMode))
	if filterMode == "" {
		filterMode = NotifyAppFilterAll
	}
	method := strings.ToUpper(strings.TrimSpace(body.Method))
	if chType == NotifyChannelWebhook {
		if method == "" {
			method = http.MethodPost
		}
		if method != http.MethodPost && method != http.MethodPut {
			return NotificationChannel{}, notificationSecretMaterial{}, fmt.Errorf("%w: webhook method must be POST or PUT", ErrNotificationInvalid)
		}
	} else {
		method = ""
	}
	serverURL := strings.TrimRight(strings.TrimSpace(body.ServerURL), "/")
	chatID := strings.TrimSpace(body.ChatID)
	topic := strings.Trim(strings.TrimSpace(body.Topic), "/")

	ch := NotificationChannel{
		ID:              id,
		Name:            name,
		Type:            chType,
		Enabled:         enabled,
		AllowPrivateLAN: body.AllowPrivateLAN,
		Events:          events,
		AppFilterMode:   filterMode,
		AppIDs:          slices.Clone(body.AppIDs),
		Groups:          slices.Clone(body.Groups),
		CooldownMinutes: cooldown,
		Method:          method,
		BodyTemplate:    body.BodyTemplate,
		ChatID:          chatID,
		ServerURL:       serverURL,
		Topic:           topic,
	}
	if existing != nil {
		ch.CredentialsSecret = existing.CredentialsSecret
		ch.TargetSummary = existing.TargetSummary
		ch.CreatedAt = existing.CreatedAt
	}

	cleanHeaders := map[string]string{}
	if len(body.CustomHeaders) > MaxNotificationCustomHeaders {
		return NotificationChannel{}, notificationSecretMaterial{}, fmt.Errorf("%w: too many custom headers", ErrNotificationInvalid)
	}
	for k, v := range body.CustomHeaders {
		hk := strings.TrimSpace(k)
		hv := strings.TrimSpace(v)
		if hk == "" || hv == "" || strings.ContainsAny(hk+hv, "\r\n\x00") {
			continue
		}
		cleanHeaders[hk] = hv
	}
	if len(cleanHeaders) == 0 {
		cleanHeaders = nil
	}
	mat := notificationSecretMaterial{
		WebhookURL:    strings.TrimSpace(body.WebhookURL),
		BotToken:      strings.TrimSpace(body.BotToken),
		AuthToken:     strings.TrimSpace(body.AuthToken),
		DeviceKey:     strings.TrimSpace(body.DeviceKey),
		SigningSecret: strings.TrimSpace(body.SigningSecret),
		CustomHeaders: cleanHeaders,
	}

	if err := ch.Validate(); err != nil {
		return NotificationChannel{}, notificationSecretMaterial{}, err
	}
	return ch, mat, nil
}

func validateNotificationChannelMaterial(ch NotificationChannel, mat notificationSecretMaterial) error {
	policy := ch.SSRFPolicy()
	switch ch.Type {
	case NotifyChannelWebhook, NotifyChannelDiscord, NotifyChannelFeishu, NotifyChannelWeCom, NotifyChannelDingTalk:
		if mat.WebhookURL == "" {
			return fmt.Errorf("%w: webhook_url is required", ErrNotificationInvalid)
		}
		if _, err := ValidateSSRFURL(mat.WebhookURL, policy); err != nil {
			return err
		}
	case NotifyChannelTelegram:
		if mat.BotToken == "" || ch.ChatID == "" {
			return fmt.Errorf("%w: bot_token and chat_id are required", ErrNotificationInvalid)
		}
		if ch.ServerURL != "" {
			if _, err := ValidateSSRFURL(ch.ServerURL, policy); err != nil {
				return err
			}
		}
	case NotifyChannelNtfy:
		if ch.Topic == "" {
			return fmt.Errorf("%w: ntfy topic is required", ErrNotificationInvalid)
		}
		base := ch.ServerURL
		if base == "" {
			base = "https://ntfy.sh"
		}
		if _, err := ValidateSSRFURL(base+"/"+url.PathEscape(ch.Topic), policy); err != nil {
			return err
		}
	case NotifyChannelBark:
		if mat.DeviceKey == "" {
			return fmt.Errorf("%w: bark device_key is required", ErrNotificationInvalid)
		}
		base := ch.ServerURL
		if base == "" {
			base = "https://api.day.app"
		}
		if _, err := ValidateSSRFURL(base+"/push", policy); err != nil {
			return err
		}
	}
	return nil
}

func mergeNotificationSecretMaterial(existing, incoming notificationSecretMaterial) notificationSecretMaterial {
	out := existing
	if incoming.WebhookURL != "" {
		out.WebhookURL = incoming.WebhookURL
	}
	if incoming.BotToken != "" {
		out.BotToken = incoming.BotToken
	}
	if incoming.AuthToken != "" {
		out.AuthToken = incoming.AuthToken
	}
	if incoming.DeviceKey != "" {
		out.DeviceKey = incoming.DeviceKey
	}
	if incoming.SigningSecret != "" {
		out.SigningSecret = incoming.SigningSecret
	}
	if len(incoming.CustomHeaders) > 0 {
		out.CustomHeaders = incoming.CustomHeaders
	}
	return out
}

func (controller *Controller) serveNotificationUpsert(writer http.ResponseWriter, request *http.Request) {
	body, err := decodeStrictJSON[NotificationChannelWriteRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "通知渠道请求格式无效"})
		return
	}
	var existingPtr *NotificationChannel
	if id := strings.TrimSpace(body.ID); id != "" {
		if existing, found, loadErr := controller.notifyStore.Get(request.Context(), id); loadErr == nil && found {
			copyExisting := existing
			existingPtr = &copyExisting
		}
	}
	ch, incomingMat, err := buildNotificationChannelFromWrite(body, existingPtr)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: sanitizeNotifyDeliveryError(err)})
		return
	}

	effectiveMat := incomingMat
	needSecretWrite := !incomingMat.empty()
	if existingPtr != nil && existingPtr.CredentialsConfigured() {
		if existingMat, readErr := controller.readNotificationCredentials(request.Context(), existingPtr.CredentialsSecret); readErr == nil {
			effectiveMat = mergeNotificationSecretMaterial(existingMat, incomingMat)
		}
	}
	if err := validateNotificationChannelMaterial(ch, effectiveMat); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: sanitizeNotifyDeliveryError(err)})
		return
	}

	var createdSecretRef string
	if needSecretWrite || (!effectiveMat.empty() && !ch.CredentialsConfigured()) {
		ref, created, storeErr := controller.storeNotificationCredentials(request.Context(), ch.ID, effectiveMat, ch.CredentialsSecret)
		if storeErr != nil {
			writeAppJSON(writer, appStatus(storeErr), appAPIResponse{Error: "保存通知渠道凭据失败"})
			return
		}
		ch.CredentialsSecret = ref
		if created {
			createdSecretRef = ref
		}
	}
	ch.TargetSummary = buildNotificationTargetSummary(ch, effectiveMat)

	saved, err := controller.notifyStore.Upsert(request.Context(), ch)
	if err != nil {
		if createdSecretRef != "" {
			controller.revokeBackupS3Credentials(request.Context(), createdSecretRef)
		}
		status := http.StatusBadRequest
		msg := "保存通知渠道失败"
		if errors.Is(err, ErrBoundExceeded) {
			msg = fmt.Sprintf("通知渠道数量已达上限（最多 %d 条）", MaxNotificationChannels)
		}
		writeAppJSON(writer, status, appAPIResponse{Error: msg})
		return
	}
	view := saved.View()
	views, _ := controller.notificationChannelViews(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		Notification:  &view,
		Notifications: views,
	})
}

func (controller *Controller) serveNotificationDelete(writer http.ResponseWriter, request *http.Request, channelID string) {
	deleted, err := controller.notifyStore.Delete(request.Context(), channelID)
	if err != nil {
		if errors.Is(err, ErrNotificationNotFound) {
			writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "通知渠道不存在"})
			return
		}
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "删除通知渠道失败"})
		return
	}
	if deleted.CredentialsSecret != "" {
		controller.revokeBackupS3Credentials(request.Context(), deleted.CredentialsSecret)
	}
	views, _ := controller.notificationChannelViews(request.Context())
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Notifications: views})
}

func (controller *Controller) serveNotificationSavedTest(writer http.ResponseWriter, request *http.Request, channelID string) {
	ch, found, err := controller.notifyStore.Get(request.Context(), channelID)
	if err != nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "暂时无法读取通知渠道"})
		return
	}
	if !found {
		writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "通知渠道不存在"})
		return
	}
	mat, err := controller.readNotificationCredentials(request.Context(), ch.CredentialsSecret)
	if err != nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "读取通知渠道凭据失败"})
		return
	}
	res := controller.deliverNotificationOnce(request.Context(), ch, mat, NotifyMessage{
		Event:    "notification.test",
		Severity: "info",
		Title:    "NRE Docker 应用测试通知",
		Message:  fmt.Sprintf("渠道「%s」测试通知发送成功，当前连接与 SSRF 策略校验正常。", ch.Name),
	})
	okVal := res.OK
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		NotifyTest: &res,
		TestOK:     &okVal,
	})
}

func (controller *Controller) serveNotificationPreSaveTest(writer http.ResponseWriter, request *http.Request) {
	body, err := decodeStrictJSON[NotificationChannelWriteRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "测试通知请求格式无效"})
		return
	}
	var existingPtr *NotificationChannel
	if id := strings.TrimSpace(body.ID); id != "" {
		if existing, found, loadErr := controller.notifyStore.Get(request.Context(), id); loadErr == nil && found {
			copyExisting := existing
			existingPtr = &copyExisting
		}
	}
	ch, incomingMat, err := buildNotificationChannelFromWrite(body, existingPtr)
	if err != nil {
		res := NotifyTestResult{OK: false, Error: sanitizeNotifyDeliveryError(err)}
		okVal := false
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: res.Error, NotifyTest: &res, TestOK: &okVal})
		return
	}
	effectiveMat := incomingMat
	if existingPtr != nil && existingPtr.CredentialsConfigured() {
		if existingMat, readErr := controller.readNotificationCredentials(request.Context(), existingPtr.CredentialsSecret); readErr == nil {
			effectiveMat = mergeNotificationSecretMaterial(existingMat, incomingMat)
		}
	}
	if err := validateNotificationChannelMaterial(ch, effectiveMat); err != nil {
		res := NotifyTestResult{OK: false, Error: sanitizeNotifyDeliveryError(err)}
		okVal := false
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: res.Error, NotifyTest: &res, TestOK: &okVal})
		return
	}
	res := controller.deliverNotificationOnce(request.Context(), ch, effectiveMat, NotifyMessage{
		Event:    "notification.test",
		Severity: "info",
		Title:    "NRE Docker 应用测试通知",
		Message:  fmt.Sprintf("渠道「%s」测试通知发送成功，当前连接与 SSRF 策略校验正常。", ch.Name),
	})
	okVal := res.OK
	writeAppJSON(writer, http.StatusOK, appAPIResponse{
		NotifyTest: &res,
		TestOK:     &okVal,
	})
}
