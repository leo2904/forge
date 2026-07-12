package contracts

import (
	"context"

	"github.com/leo2904/forge/domain"
)

type ProfileService interface {
	Resolve(ctx context.Context, operation domain.Operation) (domain.Profile, error)
}
