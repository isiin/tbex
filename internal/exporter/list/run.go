package list

import (
	"context"
	"github.com/isiin/tbex/internal/manifest"
	"os"
)

type Param struct {
	ContID string
	Long   bool
}

func Run(ctx context.Context, param Param) error {

	m, err := manifest.New()
	if err != nil {
		return err
	}

	m.GetItems(param.ContID).List(os.Stdout, param.Long)

	return nil
}
