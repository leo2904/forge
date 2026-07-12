package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/leo2904/forge/contracts"
	"github.com/leo2904/forge/domain"
	"github.com/leo2904/forge/version"
)

type Handler struct {
	kernel contracts.Kernel
	output io.Writer
}

var ErrUnknownCommand = errors.New("unknown command")

func NewHandler(kernel contracts.Kernel, output io.Writer) *Handler {
	return &Handler{
		kernel: kernel,
		output: output,
	}
}

func (h *Handler) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("command is required")
	}

	switch args[0] {
	case "ask":
		return h.ask(ctx, args[1:])
	case "version":
		_, err := fmt.Fprintln(h.output, version.Current().Short())
		return err
	default:
		return fmt.Errorf("%w: %s", ErrUnknownCommand, args[0])
	}
}

func (h *Handler) ask(ctx context.Context, args []string) error {
	input := strings.TrimSpace(strings.Join(args, " "))
	if input == "" {
		return errors.New("query cannot be empty")
	}
	operation := domain.NewQueryOperation(input)

	result, err := h.kernel.Execute(ctx, operation)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(h.output, result.Output)
	return err
}
