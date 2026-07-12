package cli

import (
	"bytes"
	"context"
	"testing"

	"github.com/leo2904/forge/domain"
)

type fakeKernel struct {
	operation domain.Operation
}

func (k *fakeKernel) Execute(_ context.Context, operation domain.Operation) (domain.Result, error) {
	k.operation = operation
	return domain.Result{Output: "ok"}, nil
}

func TestHandlerRunsAsk(t *testing.T) {
	kernel := &fakeKernel{}
	output := &bytes.Buffer{}
	handler := NewHandler(kernel, output)

	if err := handler.Run(context.Background(), []string{"ask", "hello"}); err != nil {
		t.Fatalf("run ask: %v", err)
	}

	if kernel.operation.Type != domain.OperationTypeQuery {
		t.Fatalf("unexpected operation type %q", kernel.operation.Type)
	}
	if kernel.operation.Input != "hello" {
		t.Fatalf("unexpected operation input %q", kernel.operation.Input)
	}
	if output.String() != "ok\n" {
		t.Fatalf("unexpected output %q", output.String())
	}
}
