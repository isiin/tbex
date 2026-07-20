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
)

type Manifest struct {
	Containers Containers `json:"toolboxes"`
	path       string
}

type Containers map[string]Items

type Items map[string]*Item

type Item struct {
	Type  string   `json:"type"`
	Files []string `json:"files"`
}

func New(path string) (*Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Manifest{
				path:       path,
				Containers: make(Containers),
			}, nil
		}
		return nil, fmt.Errorf("failed to open manifest: %w", err)
	}
	defer file.Close()

	var m Manifest
	if decodeErr := json.NewDecoder(file).Decode(&m); decodeErr != nil {
		return nil, fmt.Errorf("failed to decode manifest: %w", decodeErr)
	}
	if m.Containers == nil {
		m.Containers = make(Containers)
	}
	m.path = path
	return &m, nil
}

func (m *Manifest) Save() error {
	f, err := os.OpenFile(m.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to open manifest: %w", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(m); err != nil {
		return fmt.Errorf("failed to encode manifest: %w", err)
	}
	return f.Close()
}

func (c Containers) AddItem(contID, key, itemType string, files []string) {
	if _, exists := c[contID]; !exists {
		c[contID] = make(Items)
	}
	c[contID][key] = &Item{Type: itemType, Files: files}
}

func (c Containers) RemoveItem(contID, key string, removeFn func(string) error) error {
	items, exists := c[contID]
	if !exists {
		return nil
	}
	i, exists := items[key]
	if !exists {
		return nil
	}

	usedMap := make(map[string]struct{})
	for k, v := range items {
		if k == key {
			continue
		}
		for _, f := range v.Files {
			usedMap[f] = struct{}{}
		}
	}

	for _, f := range i.Files {
		if _, used := usedMap[f]; used {
			continue
		}
		if err := removeFn(f); err != nil {
			return err
		}
	}
	delete(items, key)
	if len(items) == 0 {
		delete(c, contID)
	}
	return nil
}

func (c Containers) RemoveItemAll(contID string, removeFn func(string) error) error {
	items, exists := c[contID]
	if !exists {
		return nil
	}

	deleted := make(map[string]struct{})
	for k, v := range items {
		for _, f := range v.Files {
			if _, deleted := deleted[f]; deleted {
				continue
			}
			if err := removeFn(f); err != nil {
				return err
			}
			deleted[f] = struct{}{}
		}
		delete(items, k)
	}
	delete(c, contID)
	return nil
}

func (c Containers) List(contID string, w io.Writer, long bool) {
	items, exists := c[contID]
	if !exists {
		return
	}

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

func (c Containers) ListAll(w io.Writer, long bool) {
	for _, contID := range slices.Sorted(maps.Keys(c)) {
		fmt.Fprintf(w, "[%s]\n", contID)
		c.List(contID, w, long)
		fmt.Fprintln(w)
	}
}
