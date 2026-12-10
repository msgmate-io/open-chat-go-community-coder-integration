package coder

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewConsolidationClientFromEnvPrefersForgejo(t *testing.T) {
	t.Setenv(ForgejoRepoEnv, "open-chat/open-chat-go")
	t.Setenv(ForgejoTokenEnv, "forgejo-token")
	t.Setenv(ForgejoAPIBaseEnv, "https://git.example.test/api/v1")
	t.Setenv(GitHubTokenEnv, "github-token")

	client, err := NewConsolidationClientFromEnv("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client == nil {
		t.Fatal("expected a client")
	}
	if !client.Forgejo {
		t.Fatal("expected a Forgejo client when OPEN_CHAT_FORGEJO_REPO is set")
	}
	if client.Repo != "open-chat/open-chat-go" {
		t.Fatalf("unexpected repo %q", client.Repo)
	}
	if client.BaseURL != "https://git.example.test/api/v1" {
		t.Fatalf("unexpected base %q", client.BaseURL)
	}
	if client.Token != "forgejo-token" {
		t.Fatalf("expected the Forgejo token, got %q", client.Token)
	}
}

func TestForgejoEnsureConsolidationPullRequestFiltersByBranch(t *testing.T) {
	var patched string
	var patchedBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/pulls"):
			if !strings.Contains(r.URL.RawQuery, "state=open") {
				t.Errorf("expected the open filter, got %q", r.URL.RawQuery)
			}
			io.WriteString(w, `[
				{"number":7,"head":{"ref":"feature/x"},"base":{"ref":"dev"}},
				{"number":9,"head":{"ref":"chore/consolidate-2026-12"},"base":{"ref":"dev"}}
			]`)
		case r.Method == http.MethodPatch && strings.Contains(r.URL.Path, "/pulls/9"):
			patched = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&patchedBody)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPatch:
			t.Errorf("patched an unrelated PR: %s", r.URL.Path)
			http.Error(w, "unexpected", http.StatusInternalServerError)
		default:
			http.Error(w, "unexpected", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &GitHubAPIClient{BaseURL: srv.URL, Repo: "open-chat/open-chat-go", Forgejo: true, HTTP: srv.Client()}
	number, created, err := client.EnsureConsolidationPullRequest(context.Background(), "chore/consolidate-2026-12", "dev", "title", "body")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created {
		t.Fatal("expected a refresh, not a create")
	}
	if number != 9 || patched == "" {
		t.Fatalf("expected PR 9 to be refreshed, got %d (%s)", number, patched)
	}
	if got, _ := patchedBody["title"].(string); got != "title" {
		t.Fatalf("unexpected patch body %#v", patchedBody)
	}
}

func TestForgejoMergePullRequestSendsDo(t *testing.T) {
	var body map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || !strings.HasSuffix(r.URL.Path, "/pulls/12/merge") {
			http.Error(w, "unexpected", http.StatusNotFound)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &GitHubAPIClient{BaseURL: srv.URL, Repo: "open-chat/open-chat-go", Forgejo: true, HTTP: srv.Client()}
	if err := client.MergePullRequest(context.Background(), 12); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if body["Do"] != "merge" {
		t.Fatalf("expected Forgejo Do=merge, got %#v", body)
	}
}

func TestForgejoCommitChecksFallsBackToCombinedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/check-runs"):
			http.Error(w, "not found", http.StatusNotFound)
		case strings.HasSuffix(r.URL.Path, "/status"):
			io.WriteString(w, `{"state":"success","statuses":[{"context":"PR Test Merge Requirement","state":"success"}]}`)
		default:
			http.Error(w, "unexpected", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &GitHubAPIClient{BaseURL: srv.URL, Repo: "open-chat/open-chat-go", Forgejo: true, HTTP: srv.Client()}
	state, err := client.combinedChecksState(context.Background(), "abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state != "success" {
		t.Fatalf("expected success from the combined status, got %q", state)
	}
}
