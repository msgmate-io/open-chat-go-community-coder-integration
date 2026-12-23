package coder

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

type fakeSandboxProvider struct{ id string }

func (f fakeSandboxProvider) ProvisionTemporarySandbox(context.Context, *gorm.DB, uint, TemporarySandboxRequest) (TemporarySandbox, error) {
	return TemporarySandbox{Name: f.id}, nil
}
func (f fakeSandboxProvider) DeleteTemporarySandbox(context.Context, *gorm.DB, uint, string) error {
	return nil
}

func TestTemporarySandboxProviderSeam(t *testing.T) {
	RegisterTemporarySandboxProvider(nil)
	if _, err := CurrentTemporarySandboxProvider(); !errors.Is(err, ErrNoSandboxProvider) {
		t.Fatalf("expected ErrNoSandboxProvider, got %v", err)
	}
	if HasTemporarySandboxProvider() {
		t.Fatal("HasTemporarySandboxProvider must be false without a provider")
	}
	RegisterTemporarySandboxProvider(fakeSandboxProvider{id: "public"})
	provider, err := CurrentTemporarySandboxProvider()
	if err != nil || provider == nil {
		t.Fatalf("expected provider, got %v %v", provider, err)
	}
	sandbox, err := provider.ProvisionTemporarySandbox(context.Background(), nil, 1, TemporarySandboxRequest{Name: "x"})
	if err != nil || sandbox.Name != "public" {
		t.Fatalf("unexpected provision: %+v %v", sandbox, err)
	}
	if !HasTemporarySandboxProvider() {
		t.Fatal("HasTemporarySandboxProvider must be true")
	}
	RegisterTemporarySandboxProvider(nil)
}
