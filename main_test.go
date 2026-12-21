package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseGoImport(t *testing.T) {
	html := []byte(`<head><meta charset="utf-8"><meta name="go-import" content="go.mau.fi/util git https://github.com/mautrix/go-util.git"></head>`)
	repo, err := parseGoImport("go.mau.fi/util", html)
	if err != nil || repo != "mautrix/go-util" {
		t.Fatalf("got %q, %v", repo, err)
	}
	repo, err = parseGoImport("go.mau.fi/util/exslices", html)
	if err != nil || repo != "mautrix/go-util" {
		t.Fatalf("subpackage: got %q, %v", repo, err)
	}
	if _, err = parseGoImport("go.mau.fi/utility", html); err == nil {
		t.Fatal("expected no match for a different module with the same prefix")
	}
}

func TestGitHubRepoFromModule(t *testing.T) {
	for mod, want := range map[string]string{
		"github.com/beeper/viber":   "beeper/viber",
		"github.com/imroc/req/v3":   "imroc/req",
		"github.com/beeper/req/v3":  "beeper/req",
		"github.com/beeper/x/y/z/w": "beeper/x",
	} {
		if got, ok := githubRepoFromModule(mod); !ok || got != want {
			t.Errorf("%s: got %q", mod, got)
		}
	}
	if _, ok := githubRepoFromModule("go.mau.fi/util"); ok {
		t.Error("go.mau.fi/util shouldn't resolve without a request")
	}
}

func TestShouldCheck(t *testing.T) {
	c := &checker{modules: []string{"go.mau.fi/mautrix-*", "github.com/beeper/*"}}
	for mod, want := range map[string]bool{
		"maunium.net/go/mautrix":      true,
		"go.mau.fi/util":              true,
		"go.mau.fi/mautrix-whatsapp":  true,
		"github.com/beeper/viber":     true,
		"go.mau.fi/whatsmeow":         false,
		"github.com/beeper/req/v3":    false,
		"maunium.net/go/mautrix/test": false,
	} {
		if got := c.shouldCheck(mod, false); got != want {
			t.Errorf("%s: got %v, want %v", mod, got, want)
		}
	}
	if !c.shouldCheck("maunium.net/go/mautrix", true) {
		t.Error("indirect mautrix-go should be checked")
	}
	if c.shouldCheck("github.com/beeper/groupme-lib", true) {
		t.Error("indirect dependencies matching -module patterns shouldn't be checked")
	}
}

func TestIsSubmodule(t *testing.T) {
	if !isSubmodule("github.com/beeper/megabridge", "github.com/beeper/megabridge/pkg") {
		t.Error("expected nested module to be a submodule")
	}
	if isSubmodule("github.com/beeper/megabridge", "github.com/beeper/megabridge-x") {
		t.Error("prefix without slash isn't a submodule")
	}
}

type stubTransport map[string]string

func (s stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := s[req.URL.Path]
	status := http.StatusOK
	if !ok {
		status, body = http.StatusNotFound, `{"message":"Not Found"}`
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: req}, nil
}

func TestCheckReplacedFork(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "go.mod")
	err := os.WriteFile(file, []byte(`module example.com/test

go 1.26.0

require (
	github.com/bwmarrin/discordgo v0.27.0 // indirect
	github.com/slack-go/slack v0.24.0 // indirect
	github.com/imroc/req/v3 v3.0.0 // indirect
)

replace (
	github.com/bwmarrin/discordgo => github.com/beeper/discordgo v0.0.0-20261126143814-70c4d319d690
	github.com/slack-go/slack => github.com/beeper/slackgo v0.0.0-20261127154323-dab94d3c103a
	github.com/imroc/req/v3 => ../req
)
`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	c := &checker{
		modules: []string{"github.com/beeper/*"},
		client: &http.Client{Transport: stubTransport{
			"/repos/beeper/discordgo":                               `{"default_branch":"beeper"}`,
			"/repos/beeper/slackgo":                                 `{"default_branch":"beeper"}`,
			"/repos/beeper/discordgo/compare/beeper...70c4d319d690": `{"status":"behind"}`,
			"/repos/beeper/slackgo/compare/beeper...dab94d3c103a":   `{"status":"diverged"}`,
		}},
		branches:     map[string]string{},
		repoCache:    map[string]string{},
		branchCache:  map[string]string{},
		compareCache: map[string]bool{},
	}
	problems, err := c.checkFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || problems[0].line != 13 || !strings.Contains(problems[0].msg, "isn't on the beeper branch of beeper/slackgo") {
		t.Fatalf("unexpected problems: %+v", problems)
	}

	c.modules = nil
	if problems, _ = c.checkFile(file); len(problems) != 0 {
		t.Fatalf("forks shouldn't be checked without a matching pattern: %+v", problems)
	}
}
