package contracts

import (
	"context"

	"github.com/leo2904/forge/domain"
)

type InferenceService interface {
	Generate(ctx context.Context, operation domain.Operation, profile domain.Profile) (string, error)
}
