package dockerapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAppMetaStoreCRUDAndSanitization(t *testing.T) {
	t.Parallel()

	client, readRaw := newMockHostStateClient(t)
	store := newPersistedAppMetaStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	saved, err := store.Set(ctx, AppMeta{
		AppID:       "media-core",
		DisplayName: "媒体中心 Main",
		Group:       "Media",
		Icon:        "media",
		Tags:        []string{"prod", "media", "prod", "4k"},
		Note:        "Primary node; password=mysecretpass unix:///var/run/docker.sock",
		Pinned:      true,
	})
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if saved.Icon != "media" {
		t.Fatalf("icon = %q, want media", saved.Icon)
	}
	if len(saved.Tags) != 3 {
		t.Fatalf("deduped tags = %#v, want 3 items", saved.Tags)
	}
	if strings.Contains(saved.Note, "mysecretpass") || strings.Contains(saved.Note, "docker.sock") {
		t.Fatalf("note leaked secret or docker.sock: %q", saved.Note)
	}

	got, found, err := store.Get(ctx, "media-core")
	if err != nil || !found {
		t.Fatalf("Get failed: found=%v err=%v", found, err)
	}
	if got.DisplayName != "媒体中心 Main" || got.Group != "Media" || !got.Pinned {
		t.Fatalf("got = %#v", got)
	}

	all, err := store.List(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("List = %#v err=%v", all, err)
	}

	raw := string(readRaw(pluginAppMetaStateKey))
	if strings.Contains(raw, "mysecretpass") || strings.Contains(raw, "docker.sock") {
		t.Fatalf("persisted app-meta leaked sensitive marker: %s", raw)
	}

	if err := store.Delete(ctx, "media-core"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	// Idempotent second delete.
	if err := store.Delete(ctx, "media-core"); err != nil {
		t.Fatalf("idempotent Delete failed: %v", err)
	}
	if _, found, err := store.Get(ctx, "media-core"); err != nil || found {
		t.Fatalf("deleted meta still present: found=%v err=%v", found, err)
	}
}

func TestAppMetaStoreBoundsAndValidation(t *testing.T) {
	t.Parallel()

	client, _ := newMockHostStateClient(t)
	store := newPersistedAppMetaStore(newHostCapabilityRuntime(client))
	ctx := context.Background()

	// Field bounds checks.
	if _, err := store.Set(ctx, AppMeta{AppID: "INVALID!"}); !errors.Is(err, ErrAppMetaInvalid) {
		t.Fatalf("invalid id err = %v", err)
	}
	if _, err := store.Set(ctx, AppMeta{AppID: "app-1", DisplayName: strings.Repeat("a", MaxAppMetaDisplayNameRunes+1)}); !errors.Is(err, ErrAppMetaInvalid) {
		t.Fatalf("overlong display_name err = %v", err)
	}
	if _, err := store.Set(ctx, AppMeta{AppID: "app-1", Group: strings.Repeat("g", MaxAppMetaGroupRunes+1)}); !errors.Is(err, ErrAppMetaInvalid) {
		t.Fatalf("overlong group err = %v", err)
	}
	if _, err := store.Set(ctx, AppMeta{AppID: "app-1", Note: strings.Repeat("n", MaxAppMetaNoteRunes+1)}); !errors.Is(err, ErrAppMetaInvalid) {
		t.Fatalf("overlong note err = %v", err)
	}
	if _, err := store.Set(ctx, AppMeta{AppID: "app-1", Note: "bad\nline"}); !errors.Is(err, ErrAppMetaInvalid) {
		t.Fatalf("newline in note err = %v", err)
	}
	if _, err := store.Set(ctx, AppMeta{AppID: "app-1", Tags: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}}); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("too many tags err = %v", err)
	}

	// Capacity bound check.
	for i := 0; i < MaxAppMetaEntries; i++ {
		if _, err := store.Set(ctx, AppMeta{AppID: fmt.Sprintf("app-%03d", i), Group: "default"}); err != nil {
			t.Fatalf("Set(%d) failed: %v", i, err)
		}
	}
	// Updating an existing entry at capacity must still succeed.
	if _, err := store.Set(ctx, AppMeta{AppID: "app-000", Group: "updated"}); err != nil {
		t.Fatalf("updating existing entry at capacity failed: %v", err)
	}
	// Adding a new entry beyond capacity must fail with ErrBoundExceeded.
	if _, err := store.Set(ctx, AppMeta{AppID: "app-overflow", Group: "x"}); !errors.Is(err, ErrBoundExceeded) {
		t.Fatalf("overflow Set err = %v, want ErrBoundExceeded", err)
	}
}
