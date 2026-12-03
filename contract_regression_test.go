package opsocket

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestDesiredContractRejectsTypedNilController(t *testing.T) {
	s := NewSocket()
	var controller *TestController
	if err := s.RegisterRequestController("App", controller); err == nil {
		t.Fatal("typed-nil controller accepted")
	}
	if len(s.controllers) != 0 {
		t.Fatal("typed-nil controller left operations behind")
	}
}

type partlyValidController struct{}

func (*partlyValidController) AValid(_ *Ctx, _ struct{}) error { return nil }
func (*partlyValidController) ZInvalid()                       {}

func TestDesiredContractRegistrationIsAtomic(t *testing.T) {
	s := NewSocket()
	if err := s.RegisterRequestController("Other", &TestController{}); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterRequestController("App", &partlyValidController{}); err == nil {
		t.Fatal("invalid method accepted")
	}
	if _, ok := s.controllers["App.AValid"]; ok {
		t.Fatal("failed registration left App.AValid registered")
	}
	if _, ok := s.controllers["Other.Test1"]; !ok || len(s.controllers) != 2 {
		t.Fatal("failed registration changed unrelated operations")
	}
}

type namedBytes []byte
type textByte byte

func (textByte) MarshalText() ([]byte, error) { return []byte("custom"), nil }

func TestDesiredContractGeneratesByteSlicesAsNullableBase64(t *testing.T) {
	var output strings.Builder
	if err := NewSocket().WriteTypeScript(&output, TypeScriptSchema{
		Events: map[string]any{
			"file.data":    []byte(nil),
			"file.named":   namedBytes(nil),
			"file.array":   [2]byte{},
			"file.chunks":  [][]byte(nil),
			"file.raw":     json.RawMessage(nil),
			"file.encoded": []textByte(nil),
		},
	}); err != nil {
		t.Fatal(err)
	}
	fixture, err := json.Marshal([]byte{0, 1, 2})
	if err != nil || string(fixture) != `"AAEC"` {
		t.Fatalf("JSON bytes = %s (%v), want base64 string", fixture, err)
	}
	nilFixture, err := json.Marshal([]byte(nil))
	if err != nil || string(nilFixture) != "null" {
		t.Fatalf("JSON nil bytes = %s (%v), want null", nilFixture, err)
	}
	for _, want := range []string{
		"export type FileDataEvent = string | null;",
		"export type FileNamedEvent = string | null;",
		"export type FileArrayEvent = number[];",
		"export type FileChunksEvent = (string | null)[] | null;",
		"export type FileRawEvent = unknown;",
		"export type FileEncodedEvent = string[] | null;",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("missing declaration %q", want)
		}
	}
}

func TestDesiredContractRejectsUnsupportedJSONTypes(t *testing.T) {
	cases := []struct {
		name  string
		value any
	}{
		{"channel", (chan string)(nil)},
		{"nested field", struct{ Bad func() }{}},
		{"invalid map key", map[bool]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var unsupported *json.UnsupportedTypeError
			if _, err := json.Marshal(tc.value); !errors.As(err, &unsupported) {
				t.Fatalf("JSON error = %v, want unsupported type", err)
			}
			var output strings.Builder
			err := NewSocket().WriteTypeScript(&output, TypeScriptSchema{
				Events: map[string]any{"app.unsupported": tc.value},
			})
			if !errors.As(err, &unsupported) || !strings.Contains(err.Error(), `event "app.unsupported"`) {
				t.Fatalf("generator error = %v, want the unsupported type and event name", err)
			}
			if output.Len() != 0 {
				t.Fatalf("generator wrote a partial contract:\n%s", output.String())
			}
		})
	}
}
