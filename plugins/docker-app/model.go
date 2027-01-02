// Package dockerapp contains plugin-owned Docker application orchestration
// state. The control-plane management face forwards engine, compose, and image
// work through plugin.call and keeps HTTP ingress on http.rule. The Agent
// execution face runs local docker compose CLI. Neither face dials the
// control-plane docker.socket.
package dockerapp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const (
	PluginID                 = "docker-app"
	PluginVersion            = "0.7.4"
	DeclaredResourceGroupRef = "resource-group/docker-app"
	MaxApps                  = 128
	MaxBackupRepositories    = 16
	MaxDiscoveries           = 512
	MaxComposeServices       = 128
	MaxCollectionItems       = 256
	MaxSecretRefs            = MaxCollectionItems
	// MaxImageTags is the hard ceiling for one repository tag listing.
	// maxListedTags is the number a version check actually reads: twenty
	// releases is already more than a person chooses among, and walking a
	// whole catalog is slower than it is useful. Docker Hub returns its
	// newest page first.
	MaxImageTags  = 2048
	maxListedTags = 20
)

var (
	resourceGroupRefPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._:/-]{0,127}$`)
	backupRepoIDPattern     = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,46}[a-z0-9])?$`)
	backupS3RegionPattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

var (
	ErrTypedHandlesUnavailable = errors.New("canonical public SDK has no typed Docker, Compose, HTTP-rule, or dynamic UI handles")
	ErrUnauthorized            = errors.New("operation is not authorized")
	ErrBoundExceeded           = errors.New("bounded collection limit exceeded")
	ErrInvalidCompose          = errors.New("compose YAML is invalid")
	ErrMissingComposeImage     = errors.New("compose YAML is missing a deployable image")
	ErrDeleteUnconfirmed       = errors.New("delete was not confirmed")
	ErrEngineNotReady          = errors.New("Docker engine is not ready")
	ErrAgentOffline            = errors.New("target Agent is offline")
	ErrAppAgentConflict        = errors.New("app is already bound to another Agent")
	ErrUnknownService          = errors.New("compose service is unknown")
	ErrEmptyIngressDomain      = errors.New("ingress domain is empty")
	ErrEmptyHTTPRuleRef        = errors.New("http rule ref is empty")
	ErrUnknownHTTPRule         = errors.New("http rule is unknown")
	ErrNoPublishedPort         = errors.New("app has no published port")
	ErrMissingComposeVariable  = errors.New("compose environment variable is missing")
	ErrHTTPRuleListFailed      = errors.New("http rule list failed")
)

// ServiceImage pairs a compose service name with that service's image reference.
type ServiceImage struct {
	Name  string
	Image string
}

type App struct {
	ID                 string              `json:"id"`
	AgentID            string              `json:"agent_id,omitempty"`
	Compose            string              `json:"compose"`
	Generation         string              `json:"generation"`
	SecretRefs         []string            `json:"secret_refs,omitempty"`
	AutoUpdate         *bool               `json:"auto_update,omitempty"`
	ImageLocks         map[string]string   `json:"image_locks,omitempty"`
	IgnoredUpdates     map[string][]string `json:"ignored_updates,omitempty"`
	Image              string              `json:"-"`
	ServiceImages      []ServiceImage      `json:"-"`
	RuleRef            string              `json:"-"`
	WorkDir            string              `json:"-"`
	Env                string              `json:"env,omitempty"`
	observationService string
	restoredGeneration string // catalog generation before the host rebound this app
}

func (app App) Validate() error {
	if !validID(app.ID) || !boundedText(app.Generation, 128) {
		return errors.New("app id or generation is invalid")
	}
	if app.Compose != "" && !boundedCompose(app.Compose, MaxConfigBytes) {
		return ErrInvalidCompose
	}
	if len(app.Env) > MaxConfigBytes || strings.ContainsRune(app.Env, '\x00') {
		return errors.New("compose environment is invalid")
	}
	if !boundedText(app.Image, 512) {
		return errors.New("app image is invalid")
	}
	if app.AgentID != "" && !validAgentID(app.AgentID) {
		return errors.New("agent_id is invalid")
	}
	if app.RuleRef != "" && !boundedText(app.RuleRef, 128) {
		return errors.New("rule_ref is invalid")
	}
	if len(app.SecretRefs) > MaxSecretRefs {
		return fmt.Errorf("%w: secret refs", ErrBoundExceeded)
	}
	for _, reference := range app.SecretRefs {
		if !boundedText(reference, 128) {
			return errors.New("secret reference is invalid")
		}
	}
	if _, err := sortedUnique(app.SecretRefs, MaxSecretRefs); err != nil {
		return err
	}
	if err := validateImageLocks(app.ImageLocks); err != nil {
		return err
	}
	return validateIgnoredUpdates(app.IgnoredUpdates)
}

type Configuration struct {
	Apps             []App          `json:"apps"`
	RegistryMirror   string         `json:"registry_mirror,omitempty"`
	ResourceGroupRef string         `json:"resource_group_ref,omitempty"`
	Backup           BackupSettings `json:"backup"`
}

// BackupSettings holds the global S3 backup repository pool
// (config.schema.json "backup").
type BackupSettings struct {
	S3Repositories []BackupS3Repository `json:"s3_repositories,omitempty"`
}

// BackupS3Repository is one named S3-compatible backup repository.
// CredentialsSecret carries a JSON-encoded ScopedSecretReference only;
// plaintext secret material never enters configuration.
type BackupS3Repository struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Endpoint          string `json:"endpoint"`
	Region            string `json:"region,omitempty"`
	Bucket            string `json:"bucket"`
	Prefix            string `json:"prefix,omitempty"`
	TestAgentID       string `json:"test_agent_id,omitempty"`
	CredentialsSecret string `json:"credentials_secret,omitempty"`
	IsDefault         bool   `json:"is_default,omitempty"`
}

// Configured reports whether the repository has an endpoint and bucket.
func (repo BackupS3Repository) Configured() bool {
	return strings.TrimSpace(repo.Endpoint) != "" && strings.TrimSpace(repo.Bucket) != ""
}

// CredentialsConfigured reports whether a scoped secret reference is attached.
func (repo BackupS3Repository) CredentialsConfigured() bool {
	return strings.TrimSpace(repo.CredentialsSecret) != ""
}

// IsPlaintextHTTP reports whether the repository endpoint uses http://.
func (repo BackupS3Repository) IsPlaintextHTTP() bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(repo.Endpoint)), "http://")
}

// Normalized returns a copy of repo with trimmed fields and normalized prefix/endpoint.
func (repo BackupS3Repository) Normalized() BackupS3Repository {
	repo.ID = strings.TrimSpace(repo.ID)
	repo.Name = strings.TrimSpace(repo.Name)
	repo.Endpoint = strings.TrimRight(strings.TrimSpace(repo.Endpoint), "/")
	if parsed, err := url.Parse(repo.Endpoint); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Host != "" && parsed.Opaque == "" && parsed.User == nil && parsed.RawQuery == "" &&
		parsed.Fragment == "" && strings.TrimSuffix(parsed.Path, "/") == "" {
		repo.Endpoint = parsed.Scheme + "://" + parsed.Host
	}
	repo.Region = strings.TrimSpace(repo.Region)
	repo.Bucket = strings.TrimSpace(repo.Bucket)
	repo.Prefix = strings.Trim(strings.TrimSpace(repo.Prefix), "/")
	repo.TestAgentID = strings.TrimSpace(repo.TestAgentID)
	repo.CredentialsSecret = strings.TrimSpace(repo.CredentialsSecret)
	return repo
}

// Clone returns a deep copy of settings.
func (settings BackupSettings) Clone() BackupSettings {
	if len(settings.S3Repositories) == 0 {
		return BackupSettings{}
	}
	repos := make([]BackupS3Repository, len(settings.S3Repositories))
	copy(repos, settings.S3Repositories)
	return BackupSettings{S3Repositories: repos}
}

// HasRepositories reports whether at least one S3 repository is configured.
func (settings BackupSettings) HasRepositories() bool {
	return len(settings.S3Repositories) > 0
}

// RepositoryByID looks up one configured repository by id.
func (settings BackupSettings) RepositoryByID(id string) (BackupS3Repository, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return BackupS3Repository{}, false
	}
	for _, repo := range settings.S3Repositories {
		if repo.ID == id {
			return repo, true
		}
	}
	return BackupS3Repository{}, false
}

// DefaultRepository returns the repository marked is_default, or the first
// repository when the pool is non-empty.
func (settings BackupSettings) DefaultRepository() (BackupS3Repository, bool) {
	if len(settings.S3Repositories) == 0 {
		return BackupS3Repository{}, false
	}
	for _, repo := range settings.S3Repositories {
		if repo.IsDefault {
			return repo, true
		}
	}
	return settings.S3Repositories[0], true
}

// ResolveRepository selects the named repository or the default repository when
// id is empty.
func (settings BackupSettings) ResolveRepository(id string) (BackupS3Repository, error) {
	id = strings.TrimSpace(id)
	if !settings.HasRepositories() {
		if id != "" {
			return BackupS3Repository{}, ErrBackupRepositoryNotFound
		}
		return BackupS3Repository{}, ErrBackupDestinationUnconfigured
	}
	if id == "" {
		repo, ok := settings.DefaultRepository()
		if !ok {
			return BackupS3Repository{}, ErrBackupDestinationUnconfigured
		}
		return repo, nil
	}
	repo, ok := settings.RepositoryByID(id)
	if !ok {
		return BackupS3Repository{}, ErrBackupRepositoryNotFound
	}
	return repo, nil
}

func (configuration Configuration) Validate() error {
	if err := validateRegistryMirror(configuration.RegistryMirror); err != nil {
		return err
	}
	if err := validateResourceGroupRef(configuration.ResourceGroupRef); err != nil {
		return err
	}
	if err := validateBackupSettings(configuration.Backup); err != nil {
		return err
	}
	if len(configuration.Apps) > MaxApps {
		return fmt.Errorf("%w: apps maximum is %d", ErrBoundExceeded, MaxApps)
	}
	seen := make(map[string]struct{}, len(configuration.Apps))
	for _, app := range configuration.Apps {
		if err := app.Validate(); err != nil {
			return err
		}
		if _, exists := seen[app.ID]; exists {
			return errors.New("app id is duplicated")
		}
		seen[app.ID] = struct{}{}
	}
	return nil
}

// ParseConfiguration loads one overlay document. Any unknown field, missing
// apps, invalid registry_mirror, or invalid resource_group_ref rejects the
// whole document.
func ParseConfiguration(wire []byte) (Configuration, error) {
	if len(wire) > MaxConfigBytes {
		return Configuration{}, fmt.Errorf("%w: config exceeds %d bytes", ErrBoundExceeded, MaxConfigBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.DisallowUnknownFields()
	var document struct {
		Apps             *[]App         `json:"apps"`
		RegistryMirror   string         `json:"registry_mirror"`
		ResourceGroupRef string         `json:"resource_group_ref"`
		Backup           BackupSettings `json:"backup"`
	}
	if err := decoder.Decode(&document); err != nil {
		return Configuration{}, fmt.Errorf("config JSON is invalid: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return Configuration{}, errors.New("config must contain one JSON document")
	}
	if document.Apps == nil {
		return Configuration{}, errors.New("config requires apps")
	}
	configuration := Configuration{Apps: *document.Apps, RegistryMirror: document.RegistryMirror, ResourceGroupRef: document.ResourceGroupRef, Backup: document.Backup}
	for index := range configuration.Apps {
		if err := configuration.Apps[index].bindCompose(); err != nil {
			return Configuration{}, err
		}
	}
	if err := configuration.Validate(); err != nil {
		return Configuration{}, err
	}
	configuration.Backup = normalizeBackupSettings(configuration.Backup)
	return configuration, nil
}

func (app *App) bindCompose() error {
	if !boundedCompose(app.Compose, MaxConfigBytes) {
		return ErrInvalidCompose
	}
	_, parsed, err := ParseComposeDocument(app.Compose, app.ID, app.Generation, app.RuleRef)
	if err != nil {
		return err
	}
	app.Image = parsed.Image
	app.ServiceImages = append([]ServiceImage(nil), parsed.ServiceImages...)
	app.Compose = parsed.Compose
	if err := app.normalizeServicePolicies(); err != nil {
		return err
	}
	if len(parsed.SecretRefs) == 0 {
		return nil
	}
	combined := make([]string, 0, len(app.SecretRefs)+len(parsed.SecretRefs))
	seen := make(map[string]struct{}, len(app.SecretRefs)+len(parsed.SecretRefs))
	for _, reference := range append(append([]string(nil), app.SecretRefs...), parsed.SecretRefs...) {
		if _, exists := seen[reference]; exists {
			continue
		}
		seen[reference] = struct{}{}
		combined = append(combined, reference)
	}
	normalized, err := sortedUnique(combined, MaxSecretRefs)
	if err != nil {
		return err
	}
	app.SecretRefs = normalized
	return nil
}

func validateResourceGroupRef(value string) error {
	if value == "" {
		return nil
	}
	if !resourceGroupRefPattern.MatchString(value) {
		return errors.New("resource_group_ref is invalid")
	}
	return nil
}

func validateRegistryMirror(value string) error {
	if value == "" {
		return nil
	}
	if len(value) > 512 || strings.ContainsAny(value, "\x00\r\n") {
		return errors.New("registry_mirror is invalid")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Opaque != "" {
		return errors.New("registry_mirror must be an https URL")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return errors.New("registry_mirror contains unsupported components")
	}
	return nil
}

func validBackupRepoID(value string) bool {
	return backupRepoIDPattern.MatchString(strings.TrimSpace(value))
}

// normalizeBackupSettings trims every repository's fields, strips leading/trailing
// slashes from prefixes, and ensures that when repositories exist, exactly one
// is marked as the default.
func normalizeBackupSettings(settings BackupSettings) BackupSettings {
	if len(settings.S3Repositories) == 0 {
		return BackupSettings{}
	}
	repos := make([]BackupS3Repository, len(settings.S3Repositories))
	defaultIndex := -1
	for i, repo := range settings.S3Repositories {
		normalized := repo.Normalized()
		if normalized.IsDefault && defaultIndex < 0 {
			defaultIndex = i
		} else {
			normalized.IsDefault = false
		}
		repos[i] = normalized
	}
	if defaultIndex < 0 {
		repos[0].IsDefault = true
	}
	return BackupSettings{S3Repositories: repos}
}

// validateBackupSettings checks the global S3 repository pool against the
// config.schema.json constraints.
func validateBackupSettings(settings BackupSettings) error {
	if len(settings.S3Repositories) > MaxBackupRepositories {
		return fmt.Errorf("%w: backup s3 repositories maximum is %d", ErrBoundExceeded, MaxBackupRepositories)
	}
	seen := make(map[string]struct{}, len(settings.S3Repositories))
	defaultCount := 0
	for _, raw := range settings.S3Repositories {
		if err := validateBackupS3Repository(raw); err != nil {
			return err
		}
		repo := raw.Normalized()
		if _, exists := seen[repo.ID]; exists {
			return errors.New("backup repository id is duplicated")
		}
		seen[repo.ID] = struct{}{}
		if repo.IsDefault {
			defaultCount++
		}
	}
	if defaultCount > 1 {
		return errors.New("only one default backup repository is allowed")
	}
	return nil
}

func validateBackupS3Repository(raw BackupS3Repository) error {
	repo := raw.Normalized()
	if !validBackupRepoID(repo.ID) {
		return errors.New("backup s3 repository id is invalid")
	}
	if !boundedText(repo.Name, 64) {
		return errors.New("backup s3 repository name is invalid")
	}
	if err := validateBackupS3Endpoint(raw.Endpoint); err != nil {
		return err
	}
	if repo.Region != "" && !backupS3RegionPattern.MatchString(repo.Region) {
		return errors.New("backup s3 region is invalid")
	}
	if !backupS3BucketPattern.MatchString(repo.Bucket) {
		return errors.New("backup s3 bucket is invalid")
	}
	if err := validateBackupS3Prefix(repo.Prefix); err != nil {
		return err
	}
	if repo.TestAgentID != "" && !validAgentID(repo.TestAgentID) {
		return errors.New("backup s3 test agent is invalid")
	}
	if repo.CredentialsSecret != "" && (len(repo.CredentialsSecret) > 512 || !strings.HasPrefix(repo.CredentialsSecret, "{") ||
		!strings.HasSuffix(repo.CredentialsSecret, "}") || strings.ContainsAny(repo.CredentialsSecret, "\x00\r\n")) {
		return errors.New("backup s3 credentials secret is invalid")
	}
	return nil
}

func validateBackupS3Prefix(prefix string) error {
	trimmed := strings.Trim(strings.TrimSpace(prefix), "/")
	if trimmed == "" {
		return nil
	}
	if !backupS3PrefixPattern.MatchString(trimmed) || strings.Contains(trimmed, "..") || strings.Contains(trimmed, "//") {
		return errors.New("backup s3 prefix is invalid")
	}
	return nil
}

func validateBackupS3Endpoint(value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return errors.New("backup s3 endpoint is required")
	}
	if len(trimmed) > 512 || strings.ContainsAny(trimmed, "\x00\r\n") {
		return errors.New("backup s3 endpoint is invalid")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.Opaque != "" {
		return errors.New("backup s3 endpoint must be an http or https URL")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return errors.New("backup s3 endpoint contains unsupported components")
	}
	// The execution face (backupS3EndpointHost) only accepts host[:port]
	// endpoints; a base path would be silently ignored there, so reject it here.
	if p := strings.TrimSuffix(parsed.Path, "/"); p != "" {
		return errors.New("backup s3 endpoint must not contain a path")
	}
	return nil
}

func validID(value string) bool {
	if value == "" || len(value) > 64 || value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}
	for _, current := range value {
		if (current < 'a' || current > 'z') && (current < '0' || current > '9') && current != '-' {
			return false
		}
	}
	return true
}

func boundedText(value string, maximum int) bool {
	return value != "" && len(value) <= maximum && !strings.ContainsAny(value, "\x00\r\n")
}

func boundedCompose(value string, maximum int) bool {
	return value != "" && len(value) <= maximum && !strings.ContainsRune(value, '\x00')
}

func (app *App) normalizeServicePolicies() error {
	locks, err := normalizeImageLocks(app.ImageLocks)
	if err != nil {
		return err
	}
	app.ImageLocks = locks
	ignores, err := normalizeIgnoredUpdates(app.IgnoredUpdates)
	if err != nil {
		return err
	}
	app.IgnoredUpdates = ignores
	return nil
}

func validateImageLocks(values map[string]string) error {
	if len(values) > MaxComposeServices {
		return fmt.Errorf("%w: image locks", ErrBoundExceeded)
	}
	for service, constraint := range values {
		if !validID(service) {
			return errors.New("image lock service is invalid")
		}
		if !ValidSemverConstraint(constraint) || !boundedText(strings.TrimSpace(constraint), 128) {
			return errors.New("image lock is invalid")
		}
	}
	return nil
}

func normalizeImageLocks(values map[string]string) (map[string]string, error) {
	if values == nil {
		return nil, nil
	}
	if err := validateImageLocks(values); err != nil {
		return nil, err
	}
	result := make(map[string]string, len(values))
	for service, constraint := range values {
		result[service] = strings.TrimSpace(constraint)
	}
	return result, nil
}

func validateIgnoredUpdates(values map[string][]string) error {
	if len(values) > MaxComposeServices {
		return fmt.Errorf("%w: ignored updates", ErrBoundExceeded)
	}
	for service, tags := range values {
		if !validID(service) {
			return errors.New("ignored update service is invalid")
		}
		if len(tags) > MaxCollectionItems {
			return fmt.Errorf("%w: ignored updates", ErrBoundExceeded)
		}
		seen := make(map[string]struct{}, len(tags))
		for _, tag := range tags {
			if !boundedText(tag, 128) {
				return errors.New("ignored update tag is invalid")
			}
			if _, exists := seen[tag]; exists {
				return errors.New("collection contains a duplicate value")
			}
			seen[tag] = struct{}{}
		}
	}
	return nil
}

func normalizeIgnoredUpdates(values map[string][]string) (map[string][]string, error) {
	if values == nil {
		return nil, nil
	}
	if err := validateIgnoredUpdates(values); err != nil {
		return nil, err
	}
	result := make(map[string][]string, len(values))
	for service, tags := range values {
		result[service] = append([]string(nil), tags...)
	}
	return result, nil
}

func cloneBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}

func cloneStringSlicesMap(values map[string][]string) map[string][]string {
	if values == nil {
		return nil
	}
	result := make(map[string][]string, len(values))
	for key, value := range values {
		result[key] = append([]string(nil), value...)
	}
	return result
}

func sortedUnique(values []string, maximum int) ([]string, error) {
	if len(values) > maximum {
		return nil, ErrBoundExceeded
	}
	result := append([]string(nil), values...)
	sort.Strings(result)
	for index, value := range result {
		if !boundedText(value, 512) {
			return nil, errors.New("collection value is invalid")
		}
		if index > 0 && result[index-1] == value {
			return nil, errors.New("collection contains a duplicate value")
		}
	}
	return result, nil
}
