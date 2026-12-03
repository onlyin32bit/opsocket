package opsocket

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type jsonContractFixture struct {
	Nullable *string          `json:"nullable"`
	Optional *string          `json:"optional,omitempty"`
	Count    int              `json:"count,omitempty"`
	Bytes    []byte           `json:"bytes"`
	Labels   []string         `json:"labels"`
	Scores   map[string][]int `json:"scores"`
}

func TestGeneratedTypeScriptMatchesJSONOptionality(t *testing.T) {
	value := "example"
	cases := []struct {
		name string
		data jsonContractFixture
		want string
	}{
		{"Omitted", jsonContractFixture{}, `{"nullable":null,"bytes":null,"labels":null,"scores":null}`},
		{"Populated", jsonContractFixture{
			Nullable: &value, Optional: &value, Count: 1, Bytes: []byte{0, 1, 2},
			Labels: []string{}, Scores: map[string][]int{"alice": {1}, "bob": nil},
		}, `{"nullable":"example","optional":"example","count":1,"bytes":"AAEC","labels":[],"scores":{"alice":[1],"bob":null}}`},
	}
	var assertions strings.Builder
	for _, tc := range cases {
		data, err := json.Marshal(tc.data)
		if err != nil || string(data) != tc.want {
			t.Fatalf("marshal %s = %s (%v), want %s", tc.name, data, err, tc.want)
		}
		fmt.Fprintf(&assertions, "const %s = %s satisfies FixtureUpdatedEvent;\n", tc.name, data)
	}

	var generated strings.Builder
	if err := NewSocket().WriteTypeScript(&generated, TypeScriptSchema{
		Events: map[string]any{"fixture.updated": jsonContractFixture{}},
	}); err != nil {
		t.Fatal(err)
	}
	if want := "export type FixtureUpdatedEvent = { nullable: string | null; optional?: string | null; count?: number; bytes: string | null; labels: string[] | null; scores: Record<string, number[] | null> | null };"; !strings.Contains(generated.String(), want) {
		t.Fatalf("expected %s, got:\n%s", want, generated.String())
	}

	t.Run("strict TypeScript compiler", func(t *testing.T) {
		tsc, err := exec.LookPath("tsc")
		if err != nil {
			t.Skip("tsc not on PATH; put TypeScript's bin directory on PATH to run the compiler check")
		}
		const negative = `
// @ts-expect-error nullable is required, even though its value can be null
const missingRequired = { bytes: null, labels: null, scores: null } satisfies FixtureUpdatedEvent;
// @ts-expect-error count may be omitted but is not nullable
const nullCount = { nullable: null, bytes: null, labels: null, scores: null, count: null } satisfies FixtureUpdatedEvent;
// @ts-expect-error optional may be omitted but JSON cannot send undefined
const undefinedOptional = { nullable: null, bytes: null, labels: null, scores: null, optional: undefined } satisfies FixtureUpdatedEvent;
// @ts-expect-error byte slices are base64 strings, not number arrays
const numericBytes = { nullable: null, bytes: [0, 1, 2], labels: null, scores: null } satisfies FixtureUpdatedEvent;
`
		path := filepath.Join(t.TempDir(), "contract.ts")
		if err := os.WriteFile(path, []byte(generated.String()+assertions.String()+negative), 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		if output, err := exec.CommandContext(ctx, tsc, "--noEmit", "--strict", "--exactOptionalPropertyTypes", path).CombinedOutput(); err != nil {
			t.Fatalf("tsc failed: %v\n%s", err, output)
		}
	})
}
