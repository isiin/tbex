package env

import (
	"context"
	"fmt"
	"strings"

	"github.com/isiin/tbex/internal/container"
)

type EnvConfig struct {
	IsInsideContainer bool
	ContID            string
	HostToolboxPath   string
}

func New(ctx context.Context) (*EnvConfig, error) {
	isInsideContainer := container.IsInsideContainer()
	var contID, hostToolboxPath string
	if isInsideContainer {
		c, err := container.GetContainerName()
		if err != nil {
			return nil, fmt.Errorf("failed to read container env: %w", err)
		}
		contID = strings.TrimSpace(c)
		if contID == "" {
			return nil, fmt.Errorf("failed to get container name: %w", err)
		}
		p, err := container.GetHostToolboxPath(ctx)
		if err != nil {
			return nil, err
		}
		hostToolboxPath = p
	}
	cfg := &EnvConfig{
		IsInsideContainer: isInsideContainer,
		ContID:            contID,
		HostToolboxPath:   hostToolboxPath,
	}
	return cfg, nil
}
