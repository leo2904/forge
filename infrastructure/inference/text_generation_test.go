package inference

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leo2904/forge/domain"
)

func TestExecutablePromptRunnerReturnsStdout(t *testing.T) {
	runnerPath := writeExecutable(t, "success", `#!/bin/sh
input=$(cat)
printf 'generated: %s\n' "$input"
`)

	service := NewTextGenerationService(runnerPath)

	output, err := service.Generate(
		context.Background(),
		domain.NewQueryOperation("hello"),
		domain.Profile{Name: "default"},
	)
	if err != nil {
		t.Fatalf("generate text: %v", err)
	}

	if output != "generated: hello\n" {
		t.Fatalf("unexpected output %q", output)
	}
}

func TestExecutablePromptRunnerReturnsDiagnosticsOnFailure(t *testing.T) {
	runnerPath := writeExecutable(t, "failure", `#!/bin/sh
cat >/dev/null
printf 'model failed\n' >&2
exit 42
`)

	service := NewTextGenerationService(runnerPath)

	_, err := service.Generate(
		context.Background(),
		domain.NewQueryOperation("hello"),
		domain.Profile{Name: "default"},
	)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "model failed") {
		t.Fatalf("expected diagnostics in error, got %q", err.Error())
	}
}

func TestTextGenerationServiceRequiresRunnerPath(t *testing.T) {
	service := NewTextGenerationService(" ")

	_, err := service.Generate(
		context.Background(),
		domain.NewQueryOperation("hello"),
		domain.Profile{Name: "default"},
	)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTextGenerationServiceRequiresExistingRunner(t *testing.T) {
	service := NewTextGenerationService(filepath.Join(t.TempDir(), "missing-runner"))

	_, err := service.Generate(
		context.Background(),
		domain.NewQueryOperation("hello"),
		domain.Profile{Name: "default"},
	)
	if err == nil {
		t.Fatal("expected error")
	}
}

func writeExecutable(t *testing.T, name string, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write executable: %v", err)
	}
	return path
}
