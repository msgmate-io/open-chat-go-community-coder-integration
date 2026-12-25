package coder

import "strings"

// Project forge identity.
//
// The project is self-hosted: every first-party repository (the monorepo, the
// Go/Python/TypeScript clients, the interface modules and all integrations)
// lives on the Forgejo instance at git.msgmate.io. Public repositories are in
// the `open-chat` org, private ones in `msgmate-io`. Nothing first-party is
// hosted on github.com any more, so a bare `owner/name` slug that still carries
// the historic `msgmate-io` owner is resolved to the org the repository
// actually lives in before it is rendered as a clone remote.
const (
	// ForgeHost is the self-hosted Forgejo host serving every project module.
	ForgeHost = "git.msgmate.io"
	// ForgePublicOrg owns the public (open-source) repositories.
	ForgePublicOrg = "open-chat"
	// ForgePrivateOrg owns the private repositories and the private manifests.
	ForgePrivateOrg = "msgmate-io"
)

// forgePublicRepos are the repositories that live in the public `open-chat` org.
// A repository keeps its name when it moved from the historic `msgmate-io`
// owner, so this set is what makes a stored `msgmate-io/<name>` slug resolve to
// the public org again.
var forgePublicRepos = map[string]bool{
	"git-tool-fixture":                        true,
	"homebrew-tap":                            true,
	"open-chat-go":                            true,
	"open-chat-go-build-tools":                true,
	"open-chat-go-community-coder-integration": true,
	"open-chat-go-community-sandboxes":        true,
	"open-chat-go-community-ssh-integration":  true,
	"open-chat-go-federation":                 true,
	"open-chat-go-golang-client":              true,
	"open-chat-go-harness-in-harness-integration": true,
	"open-chat-go-integration-interface":      true,
	"open-chat-go-js-client":                  true,
	"open-chat-go-mcp-integration":            true,
	"open-chat-go-python-client":              true,
	"open-chat-go-rest-api-tool-integration":  true,
	"open-chat-go-tool-interface":             true,
	"open-chat-landing-recordings":            true,
	"open-chat-localai":                       true,
	"open-chat-python-client":                 true,
	"open-chat-releases":                      true,
	"open-chat-typescript-client":             true,
	"open-chat-ui":                            true,
}

// ForgeOrgFor returns the org a repository lives in on the project forge. The
// public set wins over the given owner so a stale `msgmate-io/<public-name>`
// slug cannot produce a clone URL that does not exist; otherwise the caller's
// owner is kept and an empty owner falls back to the private org.
func ForgeOrgFor(owner, name string) string {
	if forgePublicRepos[strings.ToLower(strings.TrimSpace(name))] {
		return ForgePublicOrg
	}
	if owner = strings.ToLower(strings.TrimSpace(owner)); owner != "" {
		return owner
	}
	return ForgePrivateOrg
}

// ForgeRepoURL renders a normalized `owner/name` slug as a clone URL on the
// project forge, resolving the org first. An unusable slug yields "".
func ForgeRepoURL(slug string) string {
	owner, name, ok := cutRepoSlug(slug)
	if !ok {
		return ""
	}
	return "https://" + ForgeHost + "/" + ForgeOrgFor(owner, name) + "/" + name
}

// cutRepoSlug splits a normalized `owner/name` slug.
func cutRepoSlug(slug string) (owner, name string, ok bool) {
	slug = strings.Trim(strings.TrimSpace(slug), "/")
	idx := strings.Index(slug, "/")
	if idx <= 0 || idx == len(slug)-1 || strings.Contains(slug[idx+1:], "/") {
		return "", "", false
	}
	return slug[:idx], slug[idx+1:], true
}
