package exportapp

import (
	"bufio"
	"io"
	"maps"
	"slices"
	"strings"
)

func inspectDesktopFile(binName string, in io.Reader) (bool, []string, error) {
	var iconSet = make(map[string]struct{}, 0)
	matched := false
	var icons []string
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		kv := strings.SplitN(line, "=", 2)
		if len(kv) < 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		switch k {
		case "Exec":
			v := strings.TrimSpace(kv[1])
			if strings.Contains(v, binName) {
				matched = true
			}
		case "Icon":
			v := strings.TrimSpace(kv[1])
			iconSet[v] = struct{}{}
		default:
			continue
		}
	}
	if err := scanner.Err(); err != nil {
		return false, nil, err
	}
	if matched {
		icons = slices.Collect(maps.Keys(iconSet))
	}

	return matched, icons, nil
}
