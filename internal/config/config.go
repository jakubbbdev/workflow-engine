package config

type Config struct {
	MaxWorkers   int
	LogLevel     string
	WorkflowFile string
}

func DefaultConfig() *Config {
	return &Config{
		MaxWorkers:   5,
		LogLevel:     "info",
		WorkflowFile: "workflow.json",
	}
}
