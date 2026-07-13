package bootstrap

import (
	"bytes"
	"context"
	"testing"
)

func TestVersionDoesNotRequireInferenceRunner(t *testing.T) {
	t.Setenv("FORGE_INFERENCE_RUNNER", "")

	output := &bytes.Buffer{}
	errorOutput := &bytes.Buffer{}
	app := New(output, errorOutput)

	if err := app.Run(context.Background(), []string{"version"}); err != nil {
		t.Fatalf("run version: %v", err)
	}

	if output.String() != "Forge dev\n" {
		t.Fatalf("unexpected output %q", output.String())
	}
}
