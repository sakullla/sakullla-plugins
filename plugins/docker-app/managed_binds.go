package dockerapp

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

func bindArchiveID(source string) string {
	return fmt.Sprintf("mount-%x", sha256.Sum256([]byte(path.Clean(source))))
}

var errHostSelection = errors.New("host mount selection is invalid")

func validHostSelection(selected []string) bool {
	if len(selected) > backupVolumeMax {
		return false
	}
	seen := map[string]bool{}
	for _, src := range selected {
		clean := path.Clean(src)
		if !path.IsAbs(src) || clean == "/" || seen[clean] || len(src) > 4096 || strings.TrimSpace(src) != src || strings.Contains("/"+src+"/", "/../") || strings.ContainsAny(src, "\\:") || strings.IndexFunc(src, unicode.IsControl) >= 0 {
			return false
		}
		seen[clean] = true
	}
	return true
}

func selectedBindPlans(document string, selected []string) ([]backupVolumePlan, error) {
	plans, err := planBackupVolumes(document)
	if err != nil {
		return nil, err
	}
	if !validHostSelection(selected) {
		return nil, errHostSelection
	}
	if len(plans)+len(selected) > backupVolumeMax {
		return nil, backupRunFailure(backupRunStageVolumeLimit)
	}
	staged := map[string]bool{}
	for _, p := range plans {
		staged[p.Staged] = true
	}
	for _, p := range plans {
		if classifyBindSource(p.Spec) == bindRelative {
			id := bindArchiveID(p.Spec)
			if staged[id] {
				return nil, backupRunFailure(backupRunStageConflict, p.Spec)
			}
			staged[id] = true
		}
	}
	if len(selected) == 0 {
		return plans, nil
	}
	allowed := map[string]bool{}
	for _, b := range projectBackupScope(document).SkippedHostBinds {
		allowed[b.Source] = true
	}
	for _, src := range selected {
		id := bindArchiveID(src)
		if !allowed[src] || staged[id] {
			return nil, errHostSelection
		}
		staged[id] = true
		plans = append(plans, backupVolumePlan{Spec: src, Staged: id, Member: id})
	}
	return plans, nil
}

func (controller *Controller) archiveManagedBind(ctx context.Context, request volumeCallRequest) ([]byte, error) {
	root := controller.callWorkDirRoot(request.WorkDir)
	dir, err := AppWorkDir(root, request.AppID)
	if err != nil {
		return nil, err
	}
	id := bindArchiveID(volumeSource(request.Volume))
	staged := volumeStagedArchivePath(root, request.AppID, id)
	if os.MkdirAll(filepath.Dir(staged), 0700) != nil {
		return nil, volumeCallFailure(volumeActionBindArchive, volumeStageUnavailable)
	}
	if _, err := controller.runCommand(ctx, dir, "docker", "volume", "bind-archive", id); err != nil {
		return nil, errors.New("managed bind archive unavailable")
	}
	if info, err := os.Lstat(staged); err != nil || !info.Mode().IsRegular() {
		return nil, volumeCallFailure(volumeActionBindArchive, volumeStageArchiveMissing)
	}
	return marshalVolumeOpResult(request.AppID, id), nil
}
