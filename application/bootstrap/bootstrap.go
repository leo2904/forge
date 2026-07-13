package bootstrap

import (
	"context"
	"io"
	"log"

	"github.com/leo2904/forge/application/kernel"
	"github.com/leo2904/forge/application/pipeline"
	"github.com/leo2904/forge/infrastructure/cli"
	"github.com/leo2904/forge/infrastructure/config"
	"github.com/leo2904/forge/infrastructure/inference"
	"github.com/leo2904/forge/infrastructure/logging"
	"github.com/leo2904/forge/infrastructure/profiles"
)

type App struct {
	config config.Config
	logger *log.Logger
	cli    *cli.Handler
}

func New(output io.Writer, errorOutput io.Writer) *App {
	cfg := config.Load()
	logger := logging.New(errorOutput)

	profileService := profiles.NewDefaultService()
	inferenceService := inference.NewTextGenerationService(cfg.InferenceRunnerPath)
	executionPipeline := pipeline.New(profileService, inferenceService)
	executionKernel := kernel.New(executionPipeline)
	cliHandler := cli.NewHandler(executionKernel, output)

	return &App{
		config: cfg,
		logger: logger,
		cli:    cliHandler,
	}
}

func (a *App) Run(ctx context.Context, args []string) error {
	return a.cli.Run(ctx, args)
}
