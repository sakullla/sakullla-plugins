package dockerapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v4"
)

const (
	pluginTemplatesStateKey = "templates"

	MaxCustomTemplates          = 64
	MaxTemplateComposeBytes     = 64 * 1024
	MaxTemplateNameRunes        = 64
	MaxTemplateDescriptionRunes = 240
	MaxTemplateCategoryRunes    = 32
	MaxTemplateEnvKeys          = 128
)

var (
	// ErrTemplateInvalid rejects malformed custom Compose templates.
	ErrTemplateInvalid = errors.New("custom template is invalid")
	// ErrTemplateNotFound reports a template id that does not exist.
	ErrTemplateNotFound = errors.New("custom template is not found")

	pureComposeVarRefPattern = regexp.MustCompile(`^\$\{[A-Za-z_][A-Za-z0-9_]*\}$`)
)

// CustomTemplate is a persisted, secret-free user Compose template stored under
// the "templates" control-plane state key. It stores only env_keys, never .env values.
type CustomTemplate struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Category    string   `json:"category,omitempty"`
	Compose     string   `json:"compose"`
	EnvKeys     []string `json:"env_keys,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}

// CustomTemplateInput is the write payload accepted when creating or updating
// a custom template. Any plaintext values supplied in Env are stripped to EnvKeys.
type CustomTemplateInput struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Category    string   `json:"category,omitempty"`
	Compose     string   `json:"compose"`
	Env         string   `json:"env,omitempty"`
	EnvKeys     []string `json:"env_keys,omitempty"`
}

// StripEnvValues parses a .env document and returns only sorted, unique, valid
// variable names. All variable values are discarded immediately.
func StripEnvValues(rawEnv string) []string {
	if strings.TrimSpace(rawEnv) == "" {
		return nil
	}
	parsed := parseComposeEnvironment(rawEnv)
	if len(parsed) == 0 {
		return nil
	}
	keys := make([]string, 0, len(parsed))
	for name := range parsed {
		if validComposeVariableName(name) {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	if len(keys) > MaxTemplateEnvKeys {
		keys = keys[:MaxTemplateEnvKeys]
	}
	return keys
}

// FormatTemplateEnvPlaceholder renders empty KEY= placeholder lines for envKeys.
func FormatTemplateEnvPlaceholder(envKeys []string) string {
	if len(envKeys) == 0 {
		return ""
	}
	var out strings.Builder
	for _, key := range envKeys {
		trimmed := strings.TrimSpace(key)
		if !validComposeVariableName(trimmed) {
			continue
		}
		out.WriteString(trimmed)
		out.WriteString("=\n")
	}
	return out.String()
}

func scrubTemplateComposeSecrets(compose string) (string, []string, error) {
	if !boundedCompose(compose, MaxTemplateComposeBytes) {
		return "", nil, ErrTemplateInvalid
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(compose), &doc); err != nil {
		return "", nil, ErrInvalidCompose
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return "", nil, ErrInvalidCompose
	}
	root := doc.Content[0]
	var servicesNode *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == "services" {
			servicesNode = root.Content[i+1]
			break
		}
	}
	if servicesNode == nil || servicesNode.Kind != yaml.MappingNode || len(servicesNode.Content) == 0 {
		return "", nil, ErrInvalidCompose
	}

	modified := false
	var scrubbedKeys []string
	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcNode := servicesNode.Content[i+1]
		if svcNode.Kind != yaml.MappingNode {
			continue
		}
		for j := 0; j+1 < len(svcNode.Content); j += 2 {
			if svcNode.Content[j].Value != "environment" {
				continue
			}
			envNode := svcNode.Content[j+1]
			switch envNode.Kind {
			case yaml.MappingNode:
				for k := 0; k+1 < len(envNode.Content); k += 2 {
					key := strings.TrimSpace(envNode.Content[k].Value)
					valNode := envNode.Content[k+1]
					if !sensitiveEnvironmentName(key) || valNode.Kind != yaml.ScalarNode {
						continue
					}
					if valNode.Tag == "!!null" || strings.TrimSpace(valNode.Value) == "" {
						if validComposeVariableName(key) {
							scrubbedKeys = append(scrubbedKeys, key)
						}
						continue
					}
					if pureComposeVarRefPattern.MatchString(strings.TrimSpace(valNode.Value)) {
						if validComposeVariableName(key) {
							scrubbedKeys = append(scrubbedKeys, key)
						}
						continue
					}
					if validComposeVariableName(key) {
						valNode.Value = "${" + key + "}"
						scrubbedKeys = append(scrubbedKeys, key)
					} else {
						valNode.Value = ""
					}
					valNode.Tag = "!!str"
					valNode.Style = 0
					modified = true
				}
			case yaml.SequenceNode:
				for _, item := range envNode.Content {
					if item.Kind != yaml.ScalarNode {
						continue
					}
					k, v, hasEq := strings.Cut(item.Value, "=")
					key := strings.TrimSpace(k)
					if !sensitiveEnvironmentName(key) {
						continue
					}
					if !hasEq || strings.TrimSpace(v) == "" {
						if validComposeVariableName(key) {
							scrubbedKeys = append(scrubbedKeys, key)
						}
						continue
					}
					if pureComposeVarRefPattern.MatchString(strings.TrimSpace(v)) {
						if validComposeVariableName(key) {
							scrubbedKeys = append(scrubbedKeys, key)
						}
						continue
					}
					if validComposeVariableName(key) {
						item.Value = key + "=${" + key + "}"
						scrubbedKeys = append(scrubbedKeys, key)
					} else {
						item.Value = key + "="
					}
					item.Tag = "!!str"
					item.Style = 0
					modified = true
				}
			}
		}
	}

	resultCompose := compose
	if modified {
		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(root); err != nil {
			_ = enc.Close()
			return "", nil, ErrInvalidCompose
		}
		if err := enc.Close(); err != nil {
			return "", nil, ErrInvalidCompose
		}
		resultCompose = buf.String()
		if len(resultCompose) > MaxTemplateComposeBytes {
			return "", nil, ErrBoundExceeded
		}
	}
	return resultCompose, scrubbedKeys, nil
}

func mergeTemplateEnvKeys(compose string, rawEnv string, explicitKeys []string, scrubbedKeys []string) ([]string, error) {
	seen := map[string]struct{}{}
	add := func(name string) error {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return nil
		}
		if !validComposeVariableName(trimmed) || len(trimmed) > 128 {
			return ErrTemplateInvalid
		}
		seen[trimmed] = struct{}{}
		return nil
	}
	for _, key := range explicitKeys {
		if err := add(key); err != nil {
			return nil, err
		}
	}
	for _, key := range StripEnvValues(rawEnv) {
		_ = add(key)
	}
	for _, key := range scrubbedKeys {
		_ = add(key)
	}
	for _, ref := range AnalyzeComposeVariables(compose, "") {
		_ = add(ref.Name)
	}
	if len(seen) > MaxTemplateEnvKeys {
		return nil, ErrBoundExceeded
	}
	if len(seen) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

func buildCustomTemplate(input CustomTemplateInput, existing *CustomTemplate, now time.Time) (CustomTemplate, error) {
	id := strings.TrimSpace(input.ID)
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	category := strings.TrimSpace(input.Category)
	if !validID(id) || name == "" || !validPlainMetaText(name, MaxTemplateNameRunes) {
		return CustomTemplate{}, ErrTemplateInvalid
	}
	if !validPlainMetaText(description, MaxTemplateDescriptionRunes) {
		return CustomTemplate{}, ErrTemplateInvalid
	}
	if !validPlainMetaText(category, MaxTemplateCategoryRunes) {
		return CustomTemplate{}, ErrTemplateInvalid
	}
	if category == "" {
		category = "custom"
	}
	scrubbedCompose, scrubbedKeys, err := scrubTemplateComposeSecrets(input.Compose)
	if err != nil {
		return CustomTemplate{}, err
	}
	envKeys, err := mergeTemplateEnvKeys(scrubbedCompose, input.Env, input.EnvKeys, scrubbedKeys)
	if err != nil {
		return CustomTemplate{}, err
	}
	ts := now.UTC().Format(time.RFC3339)
	createdAt := ts
	if existing != nil && existing.CreatedAt != "" {
		createdAt = existing.CreatedAt
	}
	return CustomTemplate{
		ID:          id,
		Name:        truncateRunes(redactSecretText(name), MaxTemplateNameRunes),
		Description: truncateRunes(redactSecretText(description), MaxTemplateDescriptionRunes),
		Category:    truncateRunes(redactSecretText(category), MaxTemplateCategoryRunes),
		Compose:     scrubbedCompose,
		EnvKeys:     envKeys,
		CreatedAt:   createdAt,
		UpdatedAt:   ts,
	}, nil
}

// Validate checks a stored CustomTemplate against structural and secret-free rules.
func (tpl CustomTemplate) Validate() error {
	if !validID(tpl.ID) || tpl.Name == "" || !validPlainMetaText(tpl.Name, MaxTemplateNameRunes) {
		return ErrTemplateInvalid
	}
	if !validPlainMetaText(tpl.Description, MaxTemplateDescriptionRunes) {
		return ErrTemplateInvalid
	}
	if !validPlainMetaText(tpl.Category, MaxTemplateCategoryRunes) {
		return ErrTemplateInvalid
	}
	if !boundedCompose(tpl.Compose, MaxTemplateComposeBytes) {
		return ErrTemplateInvalid
	}
	if len(tpl.EnvKeys) > MaxTemplateEnvKeys {
		return ErrBoundExceeded
	}
	for _, key := range tpl.EnvKeys {
		if !validComposeVariableName(key) || len(key) > 128 {
			return ErrTemplateInvalid
		}
	}
	if tpl.CreatedAt != "" {
		if _, err := time.Parse(time.RFC3339, tpl.CreatedAt); err != nil {
			return ErrTemplateInvalid
		}
	}
	if tpl.UpdatedAt != "" {
		if _, err := time.Parse(time.RFC3339, tpl.UpdatedAt); err != nil {
			return ErrTemplateInvalid
		}
	}
	return nil
}

func cloneCustomTemplate(tpl CustomTemplate) CustomTemplate {
	cloned := tpl
	if len(tpl.EnvKeys) > 0 {
		cloned.EnvKeys = append([]string(nil), tpl.EnvKeys...)
	} else {
		cloned.EnvKeys = nil
	}
	return cloned
}

type templateStoreSnapshot struct {
	Items map[string]CustomTemplate `json:"items"`
}

func emptyTemplateStoreSnapshot() templateStoreSnapshot {
	return templateStoreSnapshot{Items: map[string]CustomTemplate{}}
}

func cloneTemplateStoreSnapshot(snapshot templateStoreSnapshot) templateStoreSnapshot {
	cloned := emptyTemplateStoreSnapshot()
	for id, item := range snapshot.Items {
		cloned.Items[id] = cloneCustomTemplate(item)
	}
	return cloned
}

type templateSnapshotStore interface {
	LoadTemplates(context.Context) (templateStoreSnapshot, bool, error)
	StoreTemplates(context.Context, templateStoreSnapshot) error
}

// persistedTemplateStore manages user-saved custom Compose templates under
// the "templates" control-plane state key with strict <=64 and <=1 MiB bounds.
type persistedTemplateStore struct {
	mu      sync.Mutex
	backend templateSnapshotStore
	now     func() time.Time
}

func newPersistedTemplateStore(backend templateSnapshotStore) *persistedTemplateStore {
	if backend == nil {
		return nil
	}
	return &persistedTemplateStore{backend: backend, now: time.Now}
}

// List returns all custom templates sorted newest-updated first, then by ID.
func (s *persistedTemplateStore) List(ctx context.Context) ([]CustomTemplate, error) {
	if s == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]CustomTemplate, 0, len(snapshot.Items))
	for _, item := range snapshot.Items {
		list = append(list, cloneCustomTemplate(item))
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].UpdatedAt != list[j].UpdatedAt {
			return list[i].UpdatedAt > list[j].UpdatedAt
		}
		return list[i].ID < list[j].ID
	})
	return list, nil
}

// Get fetches one custom template by ID.
func (s *persistedTemplateStore) Get(ctx context.Context, id string) (CustomTemplate, bool, error) {
	if s == nil {
		return CustomTemplate{}, false, ErrTypedHandlesUnavailable
	}
	trimmed := strings.TrimSpace(id)
	if !validID(trimmed) {
		return CustomTemplate{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return CustomTemplate{}, false, err
	}
	item, ok := snapshot.Items[trimmed]
	if !ok {
		return CustomTemplate{}, false, nil
	}
	return cloneCustomTemplate(item), true, nil
}

// Save creates or updates a custom template, stripping all .env values and
// scrubbing any sensitive inline Compose literals before persisting.
func (s *persistedTemplateStore) Save(ctx context.Context, input CustomTemplateInput) (CustomTemplate, error) {
	if s == nil {
		return CustomTemplate{}, ErrTypedHandlesUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return CustomTemplate{}, err
	}
	id := strings.TrimSpace(input.ID)
	var existingPtr *CustomTemplate
	if existing, exists := snapshot.Items[id]; exists {
		copyExisting := cloneCustomTemplate(existing)
		existingPtr = &copyExisting
	} else if len(snapshot.Items) >= MaxCustomTemplates {
		return CustomTemplate{}, ErrBoundExceeded
	}
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	tpl, err := buildCustomTemplate(input, existingPtr, nowFn())
	if err != nil {
		return CustomTemplate{}, err
	}
	snapshot.Items[tpl.ID] = cloneCustomTemplate(tpl)
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return CustomTemplate{}, ErrTemplateInvalid
	}
	if len(encoded) > MaxConfigBytes {
		return CustomTemplate{}, ErrBoundExceeded
	}
	if err := s.persist(ctx, snapshot); err != nil {
		return CustomTemplate{}, err
	}
	return cloneCustomTemplate(tpl), nil
}

// Delete removes one custom template by ID.
func (s *persistedTemplateStore) Delete(ctx context.Context, id string) error {
	if s == nil {
		return ErrTypedHandlesUnavailable
	}
	trimmed := strings.TrimSpace(id)
	if !validID(trimmed) {
		return ErrTemplateNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	if _, exists := snapshot.Items[trimmed]; !exists {
		return ErrTemplateNotFound
	}
	delete(snapshot.Items, trimmed)
	return s.persist(ctx, snapshot)
}

func (s *persistedTemplateStore) loadSnapshot(ctx context.Context) (templateStoreSnapshot, error) {
	if s.backend == nil {
		return templateStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	snapshot, found, err := s.backend.LoadTemplates(ctx)
	if err != nil {
		return templateStoreSnapshot{}, err
	}
	if !found {
		return emptyTemplateStoreSnapshot(), nil
	}
	if len(snapshot.Items) > MaxCustomTemplates {
		return templateStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	return cloneTemplateStoreSnapshot(snapshot), nil
}

func (s *persistedTemplateStore) persist(ctx context.Context, snapshot templateStoreSnapshot) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	if len(snapshot.Items) > MaxCustomTemplates {
		return ErrBoundExceeded
	}
	return s.backend.StoreTemplates(ctx, cloneTemplateStoreSnapshot(snapshot))
}

func (runtime *hostCapabilityRuntime) LoadTemplates(ctx context.Context) (templateStoreSnapshot, bool, error) {
	if runtime == nil || runtime.client == nil {
		return templateStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginTemplatesStateKey}, &response); err != nil {
		return templateStoreSnapshot{}, false, err
	}
	if !response.Found {
		return templateStoreSnapshot{}, false, nil
	}
	var snapshot templateStoreSnapshot
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &snapshot) != nil || len(snapshot.Items) > MaxCustomTemplates {
		return templateStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	cleaned := emptyTemplateStoreSnapshot()
	for id, item := range snapshot.Items {
		if item.ID != id || item.Validate() != nil {
			return templateStoreSnapshot{}, false, ErrTypedHandlesUnavailable
		}
		cleaned.Items[id] = cloneCustomTemplate(item)
	}
	return cleaned, true, nil
}

func (runtime *hostCapabilityRuntime) StoreTemplates(ctx context.Context, snapshot templateStoreSnapshot) error {
	cloned := cloneTemplateStoreSnapshot(snapshot)
	if runtime == nil || runtime.client == nil || len(cloned.Items) > MaxCustomTemplates {
		return ErrTypedHandlesUnavailable
	}
	for id, item := range cloned.Items {
		if item.ID != id {
			return ErrTemplateInvalid
		}
		if err := item.Validate(); err != nil {
			return err
		}
	}
	value, err := json.Marshal(cloned)
	if err != nil || len(value) > MaxConfigBytes {
		return ErrBoundExceeded
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginTemplatesStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}
