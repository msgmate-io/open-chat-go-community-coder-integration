package coder

import (
	"context"
	"errors"
	"sync"

	"gorm.io/gorm"
)

// TemporarySandboxRequest describes a per-chat sandbox a runtime asks the
// registered sandbox provider to provision. It is the public seam shared by the
// private msgmate_coder integration and the public community coder/sandboxes
// stack (ci#1805), so a core-only build can provision auto_sandbox workspaces
// without importing the private hook.
type TemporarySandboxRequest struct {
	Name              string
	ChatUUID          string
	Template          string
	Image             string
	Backend           string
	WorkspaceSize     string
	Description       string
	Mode              string
	WorkspaceKey      string
	Sensitive         bool
	SensitivityReason string
}

// TemporarySandbox is a provisioned sandbox: the SSH server the coder execution
// target dials, plus the stable backing reference used to tear the sandbox
// down on TTL expiry.
type TemporarySandbox struct {
	Name                 string
	SSHServerUUID        string
	SSHHost              string
	SSHPort              int
	BackingSandboxUUID   string
	Shared               bool
	NetEnv               map[string]string
	NetEnvNote           string
	NetEnvSetupScript    string
	WorkspaceUser        string
	WorkspaceUID         int
	WorkspaceHome        string
	IsolationSetupScript string
}

// TemporarySandboxProvider is implemented by a sandbox integration (private
// docker_sandbox or public community_sandboxes) and registered at init time.
type TemporarySandboxProvider interface {
	ProvisionTemporarySandbox(ctx context.Context, db *gorm.DB, ownerUserID uint, req TemporarySandboxRequest) (TemporarySandbox, error)
	DeleteTemporarySandbox(ctx context.Context, db *gorm.DB, ownerUserID uint, backingSandboxUUID string) error
}

// ErrNoSandboxProvider is returned when no sandbox provider is registered.
var ErrNoSandboxProvider = errors.New("coder: no temporary sandbox provider registered")

var (
	temporarySandboxProviderMu sync.RWMutex
	temporarySandboxProvider   TemporarySandboxProvider
)

// RegisterTemporarySandboxProvider installs the process-wide sandbox provider.
// Passing nil clears it (used by tests and by a build switching stacks).
func RegisterTemporarySandboxProvider(provider TemporarySandboxProvider) {
	temporarySandboxProviderMu.Lock()
	temporarySandboxProvider = provider
	temporarySandboxProviderMu.Unlock()
}

// CurrentTemporarySandboxProvider returns the registered provider, or
// ErrNoSandboxProvider when none is installed.
func CurrentTemporarySandboxProvider() (TemporarySandboxProvider, error) {
	temporarySandboxProviderMu.RLock()
	provider := temporarySandboxProvider
	temporarySandboxProviderMu.RUnlock()
	if provider == nil {
		return nil, ErrNoSandboxProvider
	}
	return provider, nil
}

// HasTemporarySandboxProvider reports whether a provider is installed.
func HasTemporarySandboxProvider() bool {
	_, err := CurrentTemporarySandboxProvider()
	return err == nil
}
