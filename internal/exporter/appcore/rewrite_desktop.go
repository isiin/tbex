package appcore

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
)

var placeholderRegex = regexp.MustCompile(`%[fFuUiDdCcNnMvVkK]`)

const ExportLabelNone = "none"

type RewriteDesktopSpec struct {
	ContID      string
	BinName     string
	ExtraFlags  string
	ExportLabel string
	ToolboxPath string
}

func RewriteDesktop(param RewriteDesktopSpec, in io.Reader, out io.Writer) (err error) {
	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(out)
	defer func() {
		if err == nil {
			if flushErr := writer.Flush(); flushErr != nil {
				err = flushErr
			}
		}
	}()

	for scanner.Scan() {
		line := scanner.Text()
		transformed := transformLine(line, param)
		if _, writeErr := fmt.Fprint(writer, transformed); writeErr != nil {
			return writeErr
		}
	}
	if scanErr := scanner.Err(); scanErr != nil {
		return scanErr
	}
	return nil
}

func transformLine(line string, param RewriteDesktopSpec) string {
	ret := line + "\n"
	if kv := strings.SplitN(line, "=", 2); len(kv) == 2 {
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])

		switch k {
		case "Exec":
			ret = fmt.Sprintf("#%s\n%s=%s\n", line, k, transformExec(v, param))
		case "Name":
			if newV := transformName(v, param); v != newV {
				ret = fmt.Sprintf("#%s\n%s=%s\n", line, k, newV)
			}
		case "Icon":
			if newV := transformIcon(v); v != newV {
				ret = fmt.Sprintf("#%s\n%s=%s\n", line, k, newV)
			}
		case "TryExec", "DBusActivatable":
			ret = fmt.Sprintf("#%s\n", line)
		}
	}
	return ret
}

func transformExec(v string, param RewriteDesktopSpec) string {
	if param.ExtraFlags != "" {
		loc := placeholderRegex.FindStringIndex(v)
		if loc != nil {
			idx := loc[0]
			v = fmt.Sprintf("%s %s %s",
				strings.TrimRight(v[:idx], " "),
				param.ExtraFlags,
				strings.TrimLeft(v[idx:], " "))
		} else {
			v = fmt.Sprintf("%s %s", strings.TrimRight(v, " "), param.ExtraFlags)
		}
	}
	return fmt.Sprintf("%s run -c %s -- %s", param.ToolboxPath, param.ContID, v)
}

func transformName(v string, param RewriteDesktopSpec) string {
	switch strings.TrimSpace(param.ExportLabel) {
	case ExportLabelNone:
		return v
	case "":
		return fmt.Sprintf("%s (on %s)", v, param.ContID)
	default:
		return fmt.Sprintf("%s%s", v, param.ExportLabel)
	}
}

func transformIcon(v string) string {
	if filepath.IsAbs(v) {
		canonicalized := canonicalizeIconFileName(v)
		return strings.TrimSuffix(canonicalized, filepath.Ext(v))
	}
	return v
}
