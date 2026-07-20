package env

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/isiin/tbex/internal/container"
)

type Env struct {
	ContID            string
	HostToolboxPath   string
	IsInsideContainer bool
}

func New(ctx context.Context) (*Env, error) {
	isInsideContainer := container.IsInsideContainer()
	var contID, hostToolboxPath string
	if isInsideContainer {
		c, err := container.GetContainerName()
		if err != nil {
			return nil, fmt.Errorf("failed to read container env: %w", err)
		}
		contID = strings.TrimSpace(c)
		if contID == "" {
			return nil, errors.New("failed to get container name")
		}
		p, err := container.GetHostToolboxPath(ctx)
		if err != nil {
			return nil, err
		}
		hostToolboxPath = p
	}
	cfg := &Env{
		IsInsideContainer: isInsideContainer,
		ContID:            contID,
		HostToolboxPath:   hostToolboxPath,
	}
	return cfg, nil
}
