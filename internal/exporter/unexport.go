package exporter

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/fsutil"
	"github.com/isiin/tbex/internal/manifest"
)

type UnexportParam struct {
	ContID string
	Key    string
	Type   string
}

func (p UnexportParam) validate() error {
	if strings.TrimSpace(p.ContID) == "" {
		return fmt.Errorf("container ID is required")
	}
	if strings.TrimSpace(p.Key) == "" {
		return fmt.Errorf("key is required")
	}
	return nil
}

func Unexport(ctx context.Context, m *manifest.Manifest, param UnexportParam) error {
	// validate parameter
	if err := param.validate(); err != nil {
		return err
	}

	// check cancel
	if err := ctx.Err(); err != nil {
		return err
	}

	// remove exported files following manifest
	if err := m.Containers.RemoveItem(param.ContID, param.Key, fsutil.RemoveIfExists); err != nil {
		return err
	}

	// save manifest
	if err := m.Save(); err != nil {
		return err
	}

	// run update-desktop-database
	if param.Type == "app" {
		container.RunHostUpdateDesktopDatabase(ctx, param.ContID, os.Stderr)
	}

	return nil
}
