package config

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestLoadDownloadDirMissingFile(t *testing.T) {
	dir, err := LoadDownloadDir(filepath.Join(t.TempDir(), "config.yml"))
	if err != nil || dir != "" {
		t.Fatalf("got (%q, %v), want (\"\", nil)", dir, err)
	}
}

func TestLoadDownloadDirNoSetting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, "cloudlens:\n  logoless: true\n")

	dir, err := LoadDownloadDir(path)
	if err != nil || dir != "" {
		t.Fatalf("got (%q, %v), want (\"\", nil)", dir, err)
	}
}

func TestSaveDownloadDirCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.yml")

	if err := SaveDownloadDir(path, "~/Downloads/s3"); err != nil {
		t.Fatalf("SaveDownloadDir: %v", err)
	}
	dir, err := LoadDownloadDir(path)
	if err != nil || dir != "~/Downloads/s3" {
		t.Fatalf("got (%q, %v), want (\"~/Downloads/s3\", nil)", dir, err)
	}
}

func TestSaveDownloadDirKeepsOtherKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, "cloudlens:\n  logoless: true\n  active:\n    region: eu-west-1\n  downloadDir: /old\nother: kept\n")

	if err := SaveDownloadDir(path, "/new"); err != nil {
		t.Fatalf("SaveDownloadDir: %v", err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Cloudlens struct {
			Logoless    bool   `yaml:"logoless"`
			DownloadDir string `yaml:"downloadDir"`
			Active      struct {
				Region string `yaml:"region"`
			} `yaml:"active"`
		} `yaml:"cloudlens"`
		Other string `yaml:"other"`
	}
	if err := yaml.Unmarshal(b, &got); err != nil {
		t.Fatalf("saved file is not YAML: %v\n%s", err, b)
	}
	if got.Cloudlens.DownloadDir != "/new" || !got.Cloudlens.Logoless ||
		got.Cloudlens.Active.Region != "eu-west-1" || got.Other != "kept" {
		t.Errorf("unexpected saved config:\n%s", b)
	}
}

func TestSaveDownloadDirEmptyCloudlensSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, "cloudlens:\n")

	if err := SaveDownloadDir(path, "/d"); err != nil {
		t.Fatalf("SaveDownloadDir: %v", err)
	}
	if dir, _ := LoadDownloadDir(path); dir != "/d" {
		t.Errorf("downloadDir = %q, want /d", dir)
	}
}

func TestSaveDownloadDirRejectsBadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	writeFile(t, path, "cloudlens: just-a-string\n")

	if err := SaveDownloadDir(path, "/d"); err == nil {
		t.Fatal("expected an error for a non-mapping cloudlens section")
	}
	b, _ := os.ReadFile(path)
	if string(b) != "cloudlens: just-a-string\n" {
		t.Errorf("file was changed:\n%s", b)
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cases := map[string]string{
		"~":           home,
		"~/dl/s3/":    filepath.Join(home, "dl", "s3"),
		"  ~/dl  ":    filepath.Join(home, "dl"),
		"/abs/path":   "/abs/path",
		"rel/path":    "rel/path",
		"~other/path": "~other/path",
	}
	for in, want := range cases {
		got, err := ExpandHome(in)
		if err != nil || got != want {
			t.Errorf("ExpandHome(%q) = (%q, %v), want %q", in, got, err, want)
		}
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
