package hostlist

import (
	"context"
	"fmt"
	"github.com/isiin/tbex/internal/manifest"
	"maps"
	"os"
	"slices"
)

type Param struct {
	Long bool
}

func Run(ctx context.Context, param Param) error {

	m, err := manifest.New()
	if err != nil {
		return err
	}

	for _, c := range slices.Sorted(maps.Keys(m.Containers)) {
		fmt.Printf("[%s]\n", c)
		m.GetItems(c).List(os.Stdout, param.Long)
		fmt.Println()
	}

	return nil
}
