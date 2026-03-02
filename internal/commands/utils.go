package commands

import "whyflaky/internal/config"

func loadConfigWithPath(configPath string) (*config.Config, error) {
	if configPath != "" {
		return config.LoadFrom(configPath)
	}

	cfg, err := config.Load()
	if err != nil {
		return config.DefaultConfig(), nil
	}

	return cfg, nil
}
