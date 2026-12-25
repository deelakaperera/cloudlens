package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

const (
	// DefaultS3DownloadDir is offered the first time an S3 object is downloaded.
	DefaultS3DownloadDir = "~/cloudlens/s3objects/"
	// DefaultGCSDownloadDir is offered the first time a GCS object is downloaded.
	DefaultGCSDownloadDir = "~/cloudlens/gcp_storage_objects/"

	cloudlensKey   = "cloudlens"
	downloadDirKey = "downloadDir"
)

// LoadDownloadDir returns the saved download folder from the config file at path,
// or "" when the file or the setting does not exist.
func LoadDownloadDir(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var cfg struct {
		Cloudlens *Cloudlens `yaml:"cloudlens"`
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	if cfg.Cloudlens == nil {
		return "", nil
	}
	return cfg.Cloudlens.DownloadDir, nil
}

// SaveDownloadDir stores dir as cloudlens.downloadDir in the config file at path,
// keeping every other key in the file.
func SaveDownloadDir(path, dir string) error {
	doc := yaml.MapSlice{}
	b, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := yaml.Unmarshal(b, &doc); err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
	}

	i := indexOf(doc, cloudlensKey)
	if i < 0 {
		doc = append(doc, yaml.MapItem{Key: cloudlensKey, Value: yaml.MapSlice{{Key: downloadDirKey, Value: dir}}})
	} else {
		switch section := doc[i].Value.(type) {
		case nil:
			doc[i].Value = yaml.MapSlice{{Key: downloadDirKey, Value: dir}}
		case yaml.MapSlice:
			if j := indexOf(section, downloadDirKey); j >= 0 {
				section[j].Value = dir
			} else {
				doc[i].Value = append(section, yaml.MapItem{Key: downloadDirKey, Value: dir})
			}
		default:
			return fmt.Errorf("%s: %q is not a mapping", path, cloudlensKey)
		}
	}

	out, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), DefaultDirMod); err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

// ExpandHome trims dir and replaces a leading "~" with the user's home directory.
func ExpandHome(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir != "~" && !strings.HasPrefix(dir, "~/") {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, dir[1:]), nil
}

func indexOf(doc yaml.MapSlice, key string) int {
	for i, item := range doc {
		if k, ok := item.Key.(string); ok && k == key {
			return i
		}
	}
	return -1
}
