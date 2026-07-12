package kernel

import (
	"context"

	"github.com/leo2904/forge/application/pipeline"
	"github.com/leo2904/forge/domain"
)

type Kernel struct {
	pipeline *pipeline.Pipeline
}

func New(pipeline *pipeline.Pipeline) *Kernel {
	return &Kernel{pipeline: pipeline}
}

func (k *Kernel) Execute(ctx context.Context, operation domain.Operation) (domain.Result, error) {
	return k.pipeline.Execute(ctx, operation)
}
