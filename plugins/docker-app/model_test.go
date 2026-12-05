package dockerapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestAppValidateEnforcesServicePolicyMapBounds(t *testing.T) {
	t.Parallel()
	imageLocks := make(map[string]string, MaxComposeServices+1)
	ignoredUpdates := make(map[string][]string, MaxComposeServices+1)
	for index := 0; index <= MaxComposeServices; index++ {
		service := fmt.Sprintf("service-%03d", index)
		imageLocks[service] = "^1.0.0"
		ignoredUpdates[service] = []string{"1.0.1"}
	}
	for name, app := range map[string]App{
		"image locks":     {ID: "media", Generation: "generation-1", Image: "nginx:1.27", ImageLocks: imageLocks},
		"ignored updates": {ID: "media", Generation: "generation-1", Image: "nginx:1.27", IgnoredUpdates: ignoredUpdates},
	} {
		t.Run(name, func(t *testing.T) {
			if err := app.Validate(); !errors.Is(err, ErrBoundExceeded) {
				t.Fatalf("App.Validate() error = %v, want ErrBoundExceeded", err)
			}
		})
	}
}

func TestComposeImagePairsServices(t *testing.T) {
	t.Parallel()
	document := "services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n"
	want := []ServiceImage{
		{Name: "db", Image: "postgres:16.3"},
		{Name: "web", Image: "nginx:1.27.1"},
	}
	if got := ComposeServiceImages(document); !slices.Equal(got, want) {
		t.Fatalf("ComposeServiceImages()=%v want %v", got, want)
	}
	_, app, err := ParseComposeDocument(document, "media", "generation-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(app.ServiceImages, want) {
		t.Fatalf("ParseComposeDocument ServiceImages=%v want %v", app.ServiceImages, want)
	}
	if app.Image != "postgres:16.3" && app.Image != "nginx:1.27.1" {
		t.Fatalf("derived Image=%q", app.Image)
	}
	if len(app.ServiceImages) != 2 {
		t.Fatalf("paired images=%v", app.ServiceImages)
	}
}

func TestBindComposePairsServiceImagesAndKeepsPolicies(t *testing.T) {
	t.Parallel()
	app := App{
		ID:         "media",
		Generation: "generation-1",
		Compose:    "services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n",
		ImageLocks: map[string]string{"web": " ^1.27.1 "},
		IgnoredUpdates: map[string][]string{
			"web": {"1.27.2"},
			"db":  {"16.4.0"},
		},
	}
	if err := app.bindCompose(); err != nil {
		t.Fatal(err)
	}
	want := []ServiceImage{
		{Name: "db", Image: "postgres:16.3"},
		{Name: "web", Image: "nginx:1.27.1"},
	}
	if !slices.Equal(app.ServiceImages, want) {
		t.Fatalf("ServiceImages=%v want %v", app.ServiceImages, want)
	}
	if app.ImageLocks["web"] != "^1.27.1" {
		t.Fatalf("trimmed lock=%q", app.ImageLocks["web"])
	}
	if !slices.Equal(app.IgnoredUpdates["web"], []string{"1.27.2"}) || !slices.Equal(app.IgnoredUpdates["db"], []string{"16.4.0"}) {
		t.Fatalf("ignored=%v", app.IgnoredUpdates)
	}
}

func TestParseConfigurationPersistsImageLocksAndIgnoredUpdates(t *testing.T) {
	t.Parallel()
	document := []byte(`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n  db:\n    image: postgres:16.3\n","generation":"generation-1","image_locks":{"web":"^1.27.1","db":"~16.3.0"},"ignored_updates":{"web":["1.27.2"]}}]}`)
	got, err := ParseConfiguration(document)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Apps) != 1 {
		t.Fatalf("apps=%#v", got.Apps)
	}
	app := got.Apps[0]
	wantImages := []ServiceImage{
		{Name: "db", Image: "postgres:16.3"},
		{Name: "web", Image: "nginx:1.27.1"},
	}
	if !slices.Equal(app.ServiceImages, wantImages) {
		t.Fatalf("ServiceImages=%v want %v", app.ServiceImages, wantImages)
	}
	if app.ImageLocks["web"] != "^1.27.1" || app.ImageLocks["db"] != "~16.3.0" {
		t.Fatalf("locks=%v", app.ImageLocks)
	}
	if !slices.Equal(app.IgnoredUpdates["web"], []string{"1.27.2"}) {
		t.Fatalf("ignored=%v", app.IgnoredUpdates)
	}
	wire, err := json.Marshal(cloneApps([]App{app}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wire), `"image_locks"`) || !strings.Contains(string(wire), `"ignored_updates"`) {
		t.Fatalf("StoreApps payload omitted policies: %s", wire)
	}
	var stored []App
	if err := json.Unmarshal(wire, &stored); err != nil || len(stored) != 1 {
		t.Fatalf("stored=%#v err=%v", stored, err)
	}
	if stored[0].ImageLocks["web"] != "^1.27.1" || stored[0].ImageLocks["db"] != "~16.3.0" {
		t.Fatalf("round-trip locks=%v", stored[0].ImageLocks)
	}
	if !slices.Equal(stored[0].IgnoredUpdates["web"], []string{"1.27.2"}) {
		t.Fatalf("round-trip ignored=%v", stored[0].IgnoredUpdates)
	}
	if err := stored[0].bindCompose(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored[0].ServiceImages, wantImages) {
		t.Fatalf("rebound ServiceImages=%v", stored[0].ServiceImages)
	}
}

func TestParseConfigurationRejectsUnknownOverlayKeysAndInvalidLocks(t *testing.T) {
	t.Parallel()
	for _, document := range []string{
		`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1","image_lock":{"web":"^1.27.1"}}]}`,
		`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1","locks":{"web":"^1.27.1"}}]}`,
		`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1","ignored_update":["1.27.2"]}]}`,
		`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1","image_locks":{"web":"not-a-constraint"}}]}`,
		`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1","image_locks":{"Web":"^1.27.1"}}]}`,
		`{"apps":[{"id":"media","compose":"services:\n  web:\n    image: nginx:1.27.1\n","generation":"generation-1","ignored_updates":{"web":[""]}}]}`,
	} {
		if _, err := ParseConfiguration([]byte(document)); err == nil {
			t.Fatalf("document %s was accepted", document)
		}
	}
}

func TestParseConfigurationBackupS3RepositoriesAndRejectsLegacyNode(t *testing.T) {
	t.Parallel()
	valid := []byte(`{
		"apps": [],
		"backup": {
			"s3_repositories": [
				{
					"id": "primary",
					"name": "主备份仓",
					"endpoint": "https://s3.example.test/",
					"region": "us-east-1",
					"bucket": "backups",
					"prefix": "/docker-app/",
					"credentials_secret": "{\"instance_id\":\"i1\",\"id\":\"backup-s3-primary\",\"version\":\"v1\",\"scope\":\"docker-app-backup\"}",
					"is_default": true
				},
				{
					"id": "lan-minio",
					"name": "内网 MinIO",
					"endpoint": "http://192.168.1.10:9000",
					"bucket": "lan-backups"
				}
			]
		}
	}`)
	cfg, err := ParseConfiguration(valid)
	if err != nil {
		t.Fatalf("ParseConfiguration valid s3_repositories failed: %v", err)
	}
	if len(cfg.Backup.S3Repositories) != 2 {
		t.Fatalf("repos = %#v", cfg.Backup.S3Repositories)
	}
	first := cfg.Backup.S3Repositories[0]
	if first.Endpoint != "https://s3.example.test" || first.Prefix != "docker-app" || first.Region != "us-east-1" || !first.IsDefault || first.IsPlaintextHTTP() {
		t.Fatalf("normalized first repo = %#v", first)
	}
	second := cfg.Backup.S3Repositories[1]
	if second.Endpoint != "http://192.168.1.10:9000" || !second.IsPlaintextHTTP() || second.IsDefault {
		t.Fatalf("normalized second repo = %#v", second)
	}

	// Omitting is_default normalizes the first repo as default.
	noDefault := []byte(`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://s3.example.test","bucket":"backups"}]}}`)
	cfgNoDef, err := ParseConfiguration(noDefault)
	if err != nil {
		t.Fatalf("ParseConfiguration without is_default failed: %v", err)
	}
	if !cfgNoDef.Backup.S3Repositories[0].IsDefault {
		t.Fatalf("expected first repo to be auto-default: %#v", cfgNoDef.Backup.S3Repositories)
	}

	// Legacy backup.node / backup.s3 and invalid repository definitions are rejected.
	invalidDocs := []string{
		`{"apps":[],"backup":{"node":{"enabled":true}}}`,
		`{"apps":[],"backup":{"s3":{"endpoint":"https://s3.example.test","bucket":"backups"}}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"BadID","name":"R1","endpoint":"https://s3.example.test","bucket":"backups"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"","endpoint":"https://s3.example.test","bucket":"backups"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"ftp://s3.example.test","bucket":"backups"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://s3.example.test/base","bucket":"backups"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://user:pass@s3.example.test","bucket":"backups"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://s3.example.test","bucket":"Backups"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://s3.example.test","bucket":"backups","prefix":"../escape"}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://s3.example.test","bucket":"backups","is_default":true},{"id":"r2","name":"R2","endpoint":"http://10.0.0.1:9000","bucket":"backups","is_default":true}]}}`,
		`{"apps":[],"backup":{"s3_repositories":[{"id":"r1","name":"R1","endpoint":"https://s3.example.test","bucket":"backups"},{"id":"r1","name":"Dup","endpoint":"https://s3.example.test","bucket":"backups"}]}}`,
	}
	for _, doc := range invalidDocs {
		if _, err := ParseConfiguration([]byte(doc)); err == nil {
			t.Fatalf("expected ParseConfiguration to reject %s", doc)
		}
	}

	// Exceeding MaxBackupRepositories (16) is rejected with ErrBoundExceeded.
	tooMany := make([]BackupS3Repository, MaxBackupRepositories+1)
	for i := range tooMany {
		tooMany[i] = BackupS3Repository{
			ID: fmt.Sprintf("repo-%02d", i), Name: fmt.Sprintf("Repo %d", i),
			Endpoint: "https://s3.example.test", Bucket: "backups",
		}
	}
	if err := validateBackupSettings(BackupSettings{S3Repositories: tooMany}); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("exceeding MaxBackupRepositories err = %v, want ErrBoundExceeded", err)
	}

	// Uppercase URL schemes normalize to lowercase so host config.schema.json accepts them.
	upper := []byte(`{"apps":[],"backup":{"s3_repositories":[
		{"id":"r-https","name":"HTTPS","endpoint":"HTTPS://s3.example.test/","bucket":"backups"},
		{"id":"r-http","name":"HTTP","endpoint":"HTTP://192.168.1.10:9000/","bucket":"backups"}
	]}}`)
	cfgUpper, err := ParseConfiguration(upper)
	if err != nil {
		t.Fatalf("ParseConfiguration uppercase scheme failed: %v", err)
	}
	if cfgUpper.Backup.S3Repositories[0].Endpoint != "https://s3.example.test" || cfgUpper.Backup.S3Repositories[1].Endpoint != "http://192.168.1.10:9000" {
		t.Fatalf("normalized uppercase schemes = %#v", cfgUpper.Backup.S3Repositories)
	}
}
