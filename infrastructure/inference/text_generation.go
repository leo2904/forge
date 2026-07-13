package inference

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/leo2904/forge/domain"
)

type TextGenerationService struct {
	runnerPath string
}

func NewTextGenerationService(runnerPath string) *TextGenerationService {
	return &TextGenerationService{
		runnerPath: runnerPath,
	}
}

func (s *TextGenerationService) Generate(ctx context.Context, operation domain.Operation, _ domain.Profile) (string, error) {
	return runRunner(ctx, s.runnerPath, operation.Input)
}

func runRunner(ctx context.Context, runnerPath string, prompt string) (string, error) {
	runnerPath = strings.TrimSpace(runnerPath)
	if runnerPath == "" {
		return "", errors.New("inference runner path is required")
	}

	resolvedPath, err := exec.LookPath(runnerPath)
	if err != nil {
		return "", fmt.Errorf("find inference runner: %w", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, resolvedPath)
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		diagnostics := strings.TrimSpace(stderr.String())
		if diagnostics == "" {
			return "", fmt.Errorf("run inference runner: %w", err)
		}
		return "", fmt.Errorf("run inference runner: %w: %s", err, diagnostics)
	}

	return stdout.String(), nil
}
