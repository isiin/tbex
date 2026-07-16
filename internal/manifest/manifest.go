package manifest

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/isiin/tbex/internal/fsutil"
	"github.com/isiin/tbex/internal/storage"
)

type Manifest struct {
	Containers Containers `json:"toolboxes"`
}

type Containers map[string]Items

type Items map[string]*Item

type Item struct {
	Type  string   `json:"type"`
	Files []string `json:"files"`
}

func New() (*Manifest, error) {
	path, err := storage.ManifestPath()
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Manifest{
				Containers: make(Containers),
			}, nil
		}
		return nil, err
	}
	defer file.Close()

	var m Manifest
	if err := json.NewDecoder(file).Decode(&m); err != nil {
		return nil, err
	}
	if m.Containers == nil {
		m.Containers = make(Containers)
	}
	return &m, nil
}

func (m *Manifest) GetItems(contID string) Items {
	if _, exists := m.Containers[contID]; !exists {
		m.Containers[contID] = make(Items)
	}
	return m.Containers[contID]
}

func (m *Manifest) Save() error {
	path, err := storage.ManifestPath()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return err
	}
	return f.Close()
}

func (items Items) RemoveItem(key string) error {
	i, exists := items[key]
	if !exists {
		return nil
	}
	for _, f := range i.Files {
		if err := fsutil.RemoveIfExists(f); err != nil {
			return err
		}
	}
	delete(items, key)
	return nil
}

func (items Items) List(w io.Writer, long bool) {

	for _, k := range slices.SortedFunc(maps.Keys(items), func(a, b string) int {
		if items[a].Type != items[b].Type {
			return cmp.Compare(items[a].Type, items[b].Type)
		}
		return cmp.Compare(a, b)
	}) {
		if long {
			fmt.Fprintf(w, "%s (%s)\n", k, items[k].Type)
			for _, f := range items[k].Files {
				fmt.Fprintf(w, "- %s\n", f)
			}
		} else {
			fmt.Fprintln(w, k)
		}
	}
}
