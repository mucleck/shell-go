// Package shell
package shell

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chzyer/readline"
)

func getAutoCompleter(s *Shell) *readline.PrefixCompleter {
	return readline.NewPrefixCompleter(
		readline.PcItemDynamic(func(string) []string {
			commands := make([]string, 0, len(s.builtin))

			for name := range s.builtin {
				commands = append(commands, name)
			}

			commands = append(commands, listExecutablesInPath()...)

			return commands
		}),
	)
}

func uniquePathDirectories(path string) []string {
	seen := make(map[string]struct{})
	dirs := make([]string, 0)

	for dir := range strings.SplitSeq(path, string(os.PathListSeparator)) {
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			continue
		}

		if _, exists := seen[resolved]; exists {
			continue
		}

		seen[resolved] = struct{}{}
		dirs = append(dirs, dir)
	}

	return dirs
}

func listExecutablesInPath() []string {
	executables := make([]string, 0)

	for _, pathDir := range uniquePathDirectories(os.Getenv("PATH")) {
		items, err := os.ReadDir(pathDir)
		if err != nil {
			continue
		}

		for _, item := range items {
			fullPath := filepath.Join(pathDir, item.Name())

			if isExecutable(fullPath) {
				executables = append(executables, item.Name())
			}
		}
	}

	sort.Strings(executables)
	return executables
}

func isExecutable(filepath string) bool {
	stat, err := os.Stat(filepath)
	if err != nil {
		return false
	}
	if stat.IsDir() {
		return false
	}
	return stat.Mode()&0o111 != 0
}
