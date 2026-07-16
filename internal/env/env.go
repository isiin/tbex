package env

import (
	"fmt"
	"strings"

	"github.com/isiin/tbex/internal/container"
)

type EnvConfig struct {
	ContID            string
	IsInsideContainer bool
}

func New() (*EnvConfig, error) {
	isInsideContainer := container.IsInsideContainer()
	var contID = ""
	if isInsideContainer {
		c, err := container.GetContainerName()
		if err != nil {
			return nil, fmt.Errorf("Error: failed to read container env: %w", err)
		}
		contID = strings.TrimSpace(c)
		if contID == "" {
			return nil, fmt.Errorf("Error: failed to get container name: %w", err)
		}
	}
	cfg := &EnvConfig{
		ContID:            contID,
		IsInsideContainer: isInsideContainer,
	}
	return cfg, nil
}
