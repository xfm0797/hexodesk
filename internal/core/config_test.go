package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestSite(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "_config.yml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"test","version":"6.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

const sampleConfig = `# Hexo Configuration
title: Old Title
subtitle: '副标题'
author: Alice
language: zh-CN
url: https://old.example.com
deploy:
  type: git
  repo: git@github.com:old/repo.git
  branch: gh-pages
custom_key: keep-me
`

func TestConfigUpdatePreservesUnknownKeysAndComments(t *testing.T) {
	dir := writeTestSite(t, sampleConfig)
	store := NewConfigStore(dir)

	form, err := store.Form()
	if err != nil {
		t.Fatal(err)
	}
	if form.Title != "Old Title" || form.DeployRepo != "git@github.com:old/repo.git" {
		t.Fatalf("unexpected form: %+v", form)
	}

	form.Title = "New Title"
	form.DeployRepo = "git@github.com:new/repo.git"
	if err := store.Update(form); err != nil {
		t.Fatal(err)
	}
	raw, err := store.Raw()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Hexo Configuration", "title: New Title", "custom_key: keep-me",
		"repo: git@github.com:new/repo.git", "language: zh-CN"} {
		if !strings.Contains(raw, want) {
			t.Errorf("missing %q in:\n%s", want, raw)
		}
	}
}

func TestConfigRawRejectsInvalidYAML(t *testing.T) {
	dir := writeTestSite(t, sampleConfig)
	store := NewConfigStore(dir)
	before, _ := store.Raw()
	bad := "title: [unclosed\n  - a\n"
	if err := store.WriteRaw(bad); err == nil {
		t.Fatal("invalid YAML should be rejected")
	}
	after, _ := store.Raw()
	if before != after {
		t.Error("file should not change when validation fails")
	}
}

func TestConfigRawWritesValidYAML(t *testing.T) {
	dir := writeTestSite(t, sampleConfig)
	store := NewConfigStore(dir)
	good := "title: 新标题\nauthor: Bob\nurl: https://new.example.com\n"
	if err := store.WriteRaw(good); err != nil {
		t.Fatal(err)
	}
	form, err := store.Form()
	if err != nil || form.Title != "新标题" {
		t.Fatalf("form=%+v err=%v", form, err)
	}
}

func TestConfigUpdateOnNullDeployDoesNotDuplicateKey(t *testing.T) {
	dir := writeTestSite(t, "title: Test\ndeploy:\n")
	store := NewConfigStore(dir)
	form, err := store.Form()
	if err != nil {
		t.Fatal(err)
	}
	form.DeployType = "git"
	form.DeployRepo = "git@github.com:u/r.git"
	if err := store.Update(form); err != nil {
		t.Fatal(err)
	}
	raw, _ := store.Raw()
	if strings.Count(raw, "deploy:") != 1 {
		t.Fatalf("duplicate deploy key in:\n%s", raw)
	}
	form2, err := store.Form()
	if err != nil || form2.DeployType != "git" || form2.DeployRepo != "git@github.com:u/r.git" {
		t.Fatalf("form=%+v err=%v", form2, err)
	}
}

func TestValidateDeploy(t *testing.T) {
	if problems := ValidateDeploy(ConfigForm{DeployType: "git"}); len(problems) < 2 {
		t.Errorf("expected missing repo/branch problems, got %v", problems)
	}
	if problems := ValidateDeploy(ConfigForm{DeployType: "heroku"}); len(problems) != 0 {
		t.Errorf("non-git deploy should pass, got %v", problems)
	}
	if problems := ValidateDeploy(ConfigForm{}); len(problems) == 0 {
		t.Error("empty deploy type should fail")
	}
}
