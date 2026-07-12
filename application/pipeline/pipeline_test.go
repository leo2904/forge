package pipeline

import (
	"context"
	"testing"

	"github.com/leo2904/forge/domain"
)

type profileService struct{}

func (s profileService) Resolve(_ context.Context, _ domain.Operation) (domain.Profile, error) {
	return domain.Profile{Name: "test"}, nil
}

type inferenceService struct{}

func (s inferenceService) Generate(_ context.Context, operation domain.Operation, profile domain.Profile) (string, error) {
	return profile.Name + ": " + operation.Input, nil
}

func TestPipelineExecutesQuery(t *testing.T) {
	p := New(profileService{}, inferenceService{})

	result, err := p.Execute(context.Background(), domain.NewQueryOperation("hello"))
	if err != nil {
		t.Fatalf("execute pipeline: %v", err)
	}

	if result.Output != "test: hello" {
		t.Fatalf("unexpected output %q", result.Output)
	}
}

func TestPipelineRejectsEmptyInput(t *testing.T) {
	p := New(profileService{}, inferenceService{})

	_, err := p.Execute(context.Background(), domain.NewQueryOperation(" "))
	if err == nil {
		t.Fatal("expected error")
	}
}
