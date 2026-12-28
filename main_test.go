package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sj14/confible/internal/config"
	"github.com/stretchr/testify/require"
)

func TestCommandCacheAcrossConfigPhases(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "commands.toml")
	cachePath := filepath.Join(dir, "cache")
	output := filepath.Join(dir, "output")

	run := func(before, after, want string) {
		t.Helper()
		require.NoError(t, os.WriteFile(output, nil, 0600))
		contents := "[settings]\nid = 'test'\n"
		if before != "" {
			contents += fmt.Sprintf("[[commands]]\nexec = ['echo %s >> \"%s\"']\n", before, output)
		}
		if after != "" {
			contents += fmt.Sprintf("[[commands]]\nafter_configs = true\nexec = ['echo %s >> \"%s\"']\n", after, output)
		}
		require.NoError(t, os.WriteFile(path, []byte(contents), 0600))
		require.NoError(t, processConfibleFiles([]string{path}, true, true, true, true, false, cachePath, config.ModeAppend))
		got, err := os.ReadFile(output)
		require.NoError(t, err)
		require.Equal(t, want, strings.Join(strings.Fields(string(got)), " "))
	}

	run("before", "after", "before after")
	run("before", "after", "")
	run("updated", "after", "updated")
	run("updated", "changed", "changed")
	run("", "changed", "")
	run("updated", "changed", "updated")
}
