package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestTemplateStoreStripsEnvValuesAndInlineSecrets(t *testing.T) {
	t.Parallel()

	client, readRaw := newMockHostStateClient(t)
	store := newPersistedTemplateStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	compose := `services:
  app:
    image: postgres:16
    environment:
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: hardcoded-db-password
      API_TOKEN: ${API_TOKEN:-inline-default-token}
      APP_MODE: ${APP_MODE:-prod}
  worker:
    image: redis:7
    environment:
      - REDIS_PASSWORD=redis-secret-val
      - TZ=UTC
`
	rawEnv := "POSTGRES_PASSWORD=env-secret-pw\nEXTRA_SECRET=dont-persist-me\nAPP_PORT=5432\n"

	saved, err := store.Save(ctx, CustomTemplateInput{
		ID:          "pg-stack",
		Name:        "PostgreSQL Stack",
		Description: "DB template password=leak-in-desc",
		Category:    "database",
		Compose:     compose,
		Env:         rawEnv,
		EnvKeys:     []string{"CUSTOM_FLAG"},
	})
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	wantKeys := []string{"API_TOKEN", "APP_MODE", "APP_PORT", "CUSTOM_FLAG", "EXTRA_SECRET", "POSTGRES_PASSWORD", "REDIS_PASSWORD"}
	if !reflect.DeepEqual(saved.EnvKeys, wantKeys) {
		t.Fatalf("EnvKeys = %#v, want %#v", saved.EnvKeys, wantKeys)
	}

	// Neither returned template nor raw persisted JSON may contain any secret value.
	raw := string(readRaw(pluginTemplatesStateKey))
	for _, secret := range []string{
		"hardcoded-db-password",
		"inline-default-token",
		"redis-secret-val",
		"env-secret-pw",
		"dont-persist-me",
		"5432",
		"leak-in-desc",
	} {
		if strings.Contains(saved.Compose, secret) || strings.Contains(raw, secret) {
			t.Fatalf("template leaked %q\ncompose:\n%s\nraw:\n%s", secret, saved.Compose, raw)
		}
	}

	// Non-sensitive defaults in Compose must be preserved.
	if !strings.Contains(saved.Compose, "POSTGRES_USER: admin") || !strings.Contains(saved.Compose, "TZ=UTC") {
		t.Fatalf("non-sensitive defaults were unexpectedly stripped:\n%s", saved.Compose)
	}
	// Scrubbed sensitive fields must reference ${KEY}.
	if !strings.Contains(saved.Compose, "POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}") || !strings.Contains(saved.Compose, "REDIS_PASSWORD=${REDIS_PASSWORD}") {
		t.Fatalf("scrubbed sensitive fields missing placeholder refs:\n%s", saved.Compose)
	}

	placeholder := FormatTemplateEnvPlaceholder(saved.EnvKeys)
	if !strings.Contains(placeholder, "POSTGRES_PASSWORD=\n") || strings.Contains(placeholder, "env-secret-pw") {
		t.Fatalf("placeholder = %q", placeholder)
	}

	got, found, err := store.Get(ctx, "pg-stack")
	if err != nil || !found || got.ID != "pg-stack" {
		t.Fatalf("Get = %#v found=%v err=%v", got, found, err)
	}
	if err := store.Delete(ctx, "pg-stack"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := store.Delete(ctx, "pg-stack"); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("second Delete err = %v, want ErrTemplateNotFound", err)
	}
}

func TestTemplateStoreBoundsAnd1MiBCap(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedTemplateStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	minimalCompose := "services:\n  web:\n    image: nginx:1.27\n"

	// Validation errors.
	if _, err := store.Save(ctx, CustomTemplateInput{ID: "bad!", Name: "Bad", Compose: minimalCompose}); !errors.Is(err, ErrTemplateInvalid) {
		t.Fatalf("invalid id err = %v", err)
	}
	if _, err := store.Save(ctx, CustomTemplateInput{ID: "no-services", Name: "Bad", Compose: "version: '3'\n"}); !errors.Is(err, ErrInvalidCompose) {
		t.Fatalf("missing services err = %v", err)
	}

	// MaxCustomTemplates = 64 bound.
	for i := 0; i < MaxCustomTemplates; i++ {
		_, err := store.Save(ctx, CustomTemplateInput{
			ID:      fmt.Sprintf("tpl-%02d", i),
			Name:    fmt.Sprintf("Template %d", i),
			Compose: minimalCompose,
		})
		if err != nil {
			t.Fatalf("Save(%d) failed: %v", i, err)
		}
	}
	// Updating an existing template at capacity succeeds.
	if _, err := store.Save(ctx, CustomTemplateInput{ID: "tpl-00", Name: "Updated 0", Compose: minimalCompose}); err != nil {
		t.Fatalf("update existing template at cap failed: %v", err)
	}
	// 65th distinct template fails with ErrBoundExceeded.
	if _, err := store.Save(ctx, CustomTemplateInput{ID: "tpl-overflow", Name: "Overflow", Compose: minimalCompose}); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("overflow Save err = %v, want ErrBoundExceeded", err)
	}

	// 1 MiB snapshot cap test using large (50 KiB) templates.
	client2, _ := newMockHostStateClient(t)
	store2 := newPersistedTemplateStore(newHostCapabilityRuntime(client2))
	padding := "# " + strings.Repeat("x", 48*1024) + "\n"
	largeCompose := minimalCompose + padding
	hitBound := false
	for i := 0; i < MaxCustomTemplates; i++ {
		_, err := store2.Save(ctx, CustomTemplateInput{
			ID:      fmt.Sprintf("big-%02d", i),
			Name:    fmt.Sprintf("Big %d", i),
			Compose: largeCompose,
		})
		if errors.Is(err, ErrBoundExceeded) {
			hitBound = true
			break
		}
		if err != nil {
			t.Fatalf("unexpected err at %d: %v", i, err)
		}
	}
	if !hitBound {
		t.Fatal("expected 1 MiB total snapshot cap to trigger ErrBoundExceeded")
	}
}
