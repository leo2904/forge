package contracts

import (
	"context"

	"github.com/leo2904/forge/domain"
)

type Kernel interface {
	Execute(ctx context.Context, operation domain.Operation) (domain.Result, error)
}
