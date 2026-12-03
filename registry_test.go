package opsocket

import (
	"strings"
	"testing"

	"github.com/onlyin32bit/opsocket/protocol"
)

type wrongRegistryContext struct{}

func (*wrongRegistryContext) Run(_ string, _ struct{}) error { return nil }

type wrongRegistryResult struct{}

func (*wrongRegistryResult) Run(_ *Ctx, _ struct{}) string { return "" }

func TestRegisterRequestControllerRejectsInvalidSignatures(t *testing.T) {
	cases := []struct {
		name       string
		controller any
		want       string
	}{
		{"nil interface", nil, "non-nil pointer"},
		{"non-pointer", TestController{}, "non-nil pointer"},
		{"wrong context", &wrongRegistryContext{}, "must accept (*opsocket.Ctx, Request)"},
		{"wrong return", &wrongRegistryResult{}, "must return error or (Response, error)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSocket()
			if err := s.RegisterRequestController("App", tc.controller); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("RegisterRequestController error = %v, want %q", err, tc.want)
			}
			if len(s.controllers) != 0 {
				t.Fatal("rejected controller left operations behind")
			}
		})
	}
}

func TestRegisterRequestControllerRejectsDuplicateWithoutReplacingHandler(t *testing.T) {
	s := NewSocket()
	original := &TestController{}
	duplicate := &TestController{}
	if err := s.RegisterRequestController("App", original); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterRequestController("App", duplicate); err == nil || !strings.Contains(err.Error(), "duplicate operation App.Test1") {
		t.Fatalf("expected duplicate operation error, got %v", err)
	}
	if len(s.controllers) != 2 {
		t.Fatalf("registry size = %d, want 2", len(s.controllers))
	}
	s.HandleRequest(&Ctx{}, protocol.RequestPayload{ID: "1", Type: "App.Test1"})
	if !original.Called || duplicate.Called {
		t.Fatalf("original called = %t, duplicate called = %t", original.Called, duplicate.Called)
	}
}
