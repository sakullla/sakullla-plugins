package dockerapp

import (
	"archive/tar"
	"go.yaml.in/yaml/v4"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Restore selected mounts into fresh directories. Never use the original
// host path as a destination, even when restoring over an existing app.
func restoreManagedBinds(reader *BackupArtifactReader, root, appID, compose string) (string, error) {
	members := map[string]bool{}
	for _, name := range reader.VolumeNames() {
		if strings.HasPrefix(name, "mount-") {
			members[name] = true
		}
	}
	if len(members) == 0 {
		return compose, nil
	}
	doc, services, err := parseComposeServicesMapping(compose)
	if err != nil {
		return "", err
	}
	work, err := AppWorkDir(root, appID)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(work, 0755); err != nil {
		return "", err
	}
	restored := map[string]string{}
	committed := false
	defer func() {
		if !committed {
			for _, dir := range restored {
				_ = os.RemoveAll(dir)
			}
		}
	}()
	for i := 1; i < len(services.Content); i += 2 {
		volumes := findMappingValue(services.Content[i], "volumes")
		if volumes == nil {
			continue
		}
		for _, entry := range volumes.Content {
			field := entry
			if entry.Kind == yaml.MappingNode {
				field = findMappingValue(entry, "source")
				if field == nil {
					field = findMappingValue(entry, "src")
				}
			}
			if field == nil || field.Kind != yaml.ScalarNode {
				continue
			}
			source := field.Value
			if field == entry {
				source = volumeSource(field.Value)
			}
			token := bindArchiveID(source)
			if !members[token] || classifyBindSource(source) == bindNamed {
				continue
			}
			if restored[token] == "" {
				dir, err := os.MkdirTemp(work, "nre-restored-")
				if err != nil {
					return "", err
				}
				restored[token] = dir
				if err = reader.withMember(backupVolumeMember(token), func(content io.Reader) error { return unpackManagedBind(dir, content) }); err != nil {
					return "", err
				}
			}
			field.Value = "./" + filepath.Base(restored[token]) + "/data" + strings.TrimPrefix(field.Value, source)
		}
	}
	if len(restored) != len(members) {
		return "", ErrBackupArtifactCorrupt
	}
	result, err := encodeYAMLNodePreservingStructure(doc)
	if err != nil {
		return "", err
	}
	// Reject partially rewritten alias/merge configurations.
	var check composeBindDocument
	if yaml.Unmarshal([]byte(result), &check) != nil {
		return "", ErrInvalidCompose
	}
	for _, svc := range check.Services {
		for _, v := range svc.Volumes {
			if members[bindArchiveID(v.Source)] && classifyBindSource(v.Source) != bindNamed {
				return "", ErrBackupArtifactCorrupt
			}
		}
	}
	committed = true
	return result, nil
}

func unpackManagedBind(dir string, content io.Reader) error {
	dest, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer dest.Close()
	tr := tar.NewReader(content)
	links := map[string]string{}
	var dirs []tar.Header
	first := true
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := h.Name
		if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") || first != (name == "data") || (!first && !strings.HasPrefix(name, "data/")) {
			return ErrBackupArtifactCorrupt
		}
		first = false
		switch h.Typeflag {
		case tar.TypeDir:
			if err = dest.Mkdir(name, 0700); err != nil {
				return err
			}
			dirs = append(dirs, *h)
		case tar.TypeReg:
			file, err := dest.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
			if err != nil {
				return err
			}
			_, err = io.CopyN(file, tr, h.Size)
			if err == nil {
				err = file.Chmod(h.FileInfo().Mode().Perm())
			}
			closeErr := file.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
		case tar.TypeSymlink:
			link := h.Linkname
			if name == "data" || links[name] != "" || link == "" || path.IsAbs(link) || strings.ContainsAny(link, "\\:") || !strings.HasPrefix(path.Join(path.Dir(name), link), "data/") {
				return ErrBackupArtifactCorrupt
			}
			links[name] = link
		default:
			return ErrBackupArtifactCorrupt
		}
	}
	if first {
		return ErrBackupArtifactCorrupt
	}
	for name, target := range links {
		if err := dest.Symlink(target, name); err != nil {
			return err
		}
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := dest.Chmod(dirs[i].Name, dirs[i].FileInfo().Mode().Perm()); err != nil {
			return err
		}
	}
	return nil
}
