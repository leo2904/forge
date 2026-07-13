package config

import "os"

type Config struct {
	AppName             string
	InferenceRunnerPath string
}

func Load() Config {
	return Config{
		AppName:             "forge",
		InferenceRunnerPath: os.Getenv("FORGE_INFERENCE_RUNNER"),
	}
}
