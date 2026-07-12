package pipeline

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/leo2904/forge/contracts"
	"github.com/leo2904/forge/domain"
)

type Pipeline struct {
	profiles  contracts.ProfileService
	inference contracts.InferenceService
}

func New(profiles contracts.ProfileService, inference contracts.InferenceService) *Pipeline {
	return &Pipeline{
		profiles:  profiles,
		inference: inference,
	}
}

func (p *Pipeline) Execute(ctx context.Context, operation domain.Operation) (domain.Result, error) {
	state := State{Operation: operation}

	if err := validate(state.Operation); err != nil {
		return domain.Result{}, err
	}

	profile, err := p.profiles.Resolve(ctx, state.Operation)
	if err != nil {
		return domain.Result{}, fmt.Errorf("resolve profile: %w", err)
	}
	state.Profile = profile

	output, err := p.inference.Generate(ctx, state.Operation, state.Profile)
	if err != nil {
		return domain.Result{}, fmt.Errorf("execute inference: %w", err)
	}
	state.Output = output

	return domain.Result{Output: state.Output}, nil
}

func validate(operation domain.Operation) error {
	if operation.Type != domain.OperationTypeQuery {
		return fmt.Errorf("unsupported operation type %q", operation.Type)
	}
	if strings.TrimSpace(operation.Input) == "" {
		return errors.New("operation input is required")
	}
	return nil
}
