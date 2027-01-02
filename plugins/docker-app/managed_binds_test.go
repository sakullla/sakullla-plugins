package dockerapp

import (
	"archive/tar"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureBinds = "services:\n  app:\n    image: example\n    volumes:\n      - /mnt/fixture:/data:ro\n      - {type: bind, source: /mnt/fixture, target: /mirror}\n      - /etc/timezone:/etc/timezone:ro\n"

func TestManagedSelection(t *testing.T) {
	plans, err := selectedBindPlans(fixtureBinds, nil)
	if err != nil || len(plans) != 0 {
		t.Fatal(plans, err)
	}
	for _, sel := range [][]string{{"/"}, {"/not-mounted"}, {"./db"}, {"/mnt/../fixture"}, {"/mnt/fixture", "/mnt/fixture"}} {
		if _, err := selectedBindPlans(fixtureBinds, sel); !errors.Is(err, errHostSelection) {
			t.Fatal(sel, err)
		}
	}
	policy := BackupSchedulePolicy{Enabled: true, Cron: "0 3 * * *", KeepLast: 7, HostBinds: []string{"/mnt/fixture"}}
	if _, err := normalizeScheduleState(ScheduleState{BackupDefault: policy}); err == nil {
		t.Fatal("global opt-in accepted")
	}
	state, err := normalizeScheduleState(ScheduleState{BackupApps: map[string]BackupSchedulePolicy{"media": policy}})
	if err != nil {
		t.Fatal(err)
	}
	runtime, stub := newBackupRunRuntime(t, backupRunTestApp(fixtureBinds))
	opts := BackupRunOptions{HostBinds: state.BackupApps["media"].HostBinds}
	if _, err := runtime.RunBackupWithOptions(t.Context(), "media", backupRunTestRepo(), "", opts); err != nil {
		t.Fatal(err)
	}
	if len(stub.volumeSpecs) != 1 || stub.volumeSpecs[0] != "/mnt/fixture" || len(stub.uploadPayloads) != 1 {
		t.Fatal(stub.volumeSpecs)
	}
	runtime, stub = newBackupRunRuntime(t, backupRunTestApp("services: {app: {image: example}}"))
	if _, err := runtime.RunBackupWithOptions(t.Context(), "media", backupRunTestRepo(), "", opts); err == nil || len(stub.uploadPayloads) > 0 {
		t.Fatal("stale selection dispatched")
	}
}

func TestManagedBindRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, h := range []*tar.Header{{Name: "data", Typeflag: tar.TypeDir, Mode: 0700}, {Name: "data/example", Typeflag: tar.TypeReg, Mode: 0600, Size: 7}} {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tw.Write([]byte("fixture")); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	id := bindArchiveID("/mnt/fixture")
	a, err := CreateBackupArtifact(t.TempDir(), BackupSource{AppID: "media", Compose: fixtureBinds, Volumes: []BackupVolumeSource{{Name: id, Tar: &buf}}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := OpenBackupArtifact(a.Path)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	compose, err := restoreManagedBinds(r, root, "copy", fixtureBinds)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(compose, "/mnt/fixture") || !strings.Contains(compose, ":/data:ro") || !strings.Contains(compose, "/etc/timezone:") {
		t.Fatal(compose)
	}
	w, err := PrepareAppWorkspace(root, "copy", compose)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Binds) != 3 || w.Binds[0].HostPath != w.Binds[1].HostPath || !w.Binds[0].Relative {
		t.Fatal(w.Binds)
	}
	got, err := os.ReadFile(filepath.Join(w.Binds[0].HostPath, "example"))
	if err != nil || string(got) != "fixture" {
		t.Fatal(err, string(got))
	}
}

func TestManagedBindRejectUnsafeTar(t *testing.T) {
	for _, h := range []*tar.Header{{Name: "data/../evil", Typeflag: tar.TypeReg}, {Name: "data/link", Typeflag: tar.TypeSymlink, Linkname: "../../evil"}, {Name: "data/dev", Typeflag: tar.TypeFifo}, {Name: "/data/file", Typeflag: tar.TypeReg}} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		if err := w.WriteHeader(&tar.Header{Name: "data", Typeflag: tar.TypeDir, Mode: 0700}); err != nil {
			t.Fatal(err)
		}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if unpackManagedBind(t.TempDir(), &b) == nil {
			t.Fatal("unsafe tar accepted", h)
		}
	}
}

func TestManagedBindProxySelector(t *testing.T) {
	root := t.TempDir()
	runner, argv := namedVolumeProxyRunner(t, root, func(args []string) ([]byte, error) {
		if args[1] != "bind-archive" || args[2] != bindArchiveID("/mnt/fixture") {
			t.Fatal(args)
		}
		return nil, os.WriteFile(volumeStagedArchivePath(root, "media", args[2]), []byte("fixture"), 0600)
	})
	ctrl := newCallController(t, root, runner, nil)
	if _, err := callVolumeAction(t, ctrl, volumeActionBindArchive, "media", "/mnt/fixture"); err != nil || len(*argv) != 1 {
		t.Fatal(err)
	}
	if _, err := callVolumeAction(t, ctrl, volumeActionBindArchive, "media", "/"); err == nil || len(*argv) != 1 {
		t.Fatal("root dispatched")
	}
}
