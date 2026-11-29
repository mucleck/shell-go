// Package shell
package shell

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (s *Shell) getCommandMatches(input string) (matches []string) {
	seen := make(map[string]struct{})

	addMatch := func(name string) {
		if !strings.HasPrefix(name, input) {
			return
		}

		if _, exists := seen[name]; exists {
			return
		}

		seen[name] = struct{}{}
		matches = append(matches, name)
	}

	// Builtins
	for name := range s.builtin {
		addMatch(name)
	}

	// PATH
	for dir := range strings.SplitSeq(s.path, string(os.PathListSeparator)) {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, f := range files {
			if !strings.HasPrefix(f.Name(), input) {
				continue
			}

			info, err := os.Stat(filepath.Join(dir, f.Name()))
			if err != nil {
				continue
			}

			if info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
				addMatch(f.Name())
			}
		}
	}

	slices.Sort(matches)
	return matches
}

func (s *Shell) getFilesMatches(input string) (matches []string) {
	path := "./"
	fakePath := ""
	if strings.Contains(input, "/") {
		separatorPos := strings.LastIndex(input, "/") + 1
		path = input[:separatorPos]
		input = input[separatorPos:]

		// fix path if relative
		if path[0] != '/' {
			fakePath = path
			path = "./" + path
		} else {
			fakePath = path
		}
	}

	files, err := os.ReadDir(path)
	if err != nil {
		// cant open dir
		return matches
	}

	for _, f := range files {
		if !strings.HasPrefix(f.Name(), input) {
			continue
		}

		// if f.IsDir() {
		// 	matches = append(matches, fakePath+f.Name()+"/")
		// } else {
		// 	matches = append(matches, f.Name())
		// }
		//
		name := fakePath + f.Name()
		if f.IsDir() {
			matches = append(matches, name+"/")
		} else {
			matches = append(matches, name)
		}

	}

	return matches
}

func getArgument(input string) (arg string, start int) {
	spacePos := strings.LastIndex(input, " ")
	return input[spacePos+1:], spacePos + 1
}

func longestCommonPrefix(matches []string) string {
	if len(matches) == 0 {
		return ""
	}

	prefix := matches[0]

	for _, match := range matches[1:] {
		for !strings.HasPrefix(match, prefix) {
			prefix = prefix[:len(prefix)-1]

			if prefix == "" {
				return ""
			}
		}
	}

	return prefix
}

func completingCommand(input []byte) bool {
	return !strings.ContainsAny(string(input), " ")
}

func cleanUpPaths(m []string) {
	for i, match := range m {
		hasSlash := strings.HasSuffix(match, "/")
		m[i] = filepath.Base(strings.TrimSuffix(match, "/"))

		if hasSlash {
			m[i] += "/"
		}
	}
}
