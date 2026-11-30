// Package shell
package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (s *Shell) completeCommand(line *[]byte) (skip bool) {
	matches := s.getCommandMatches(string(*line))

	switch len(matches) {
	case 0:
		fmt.Print("\a")
	case 1:
		suffix := matches[0][len(*line):]
		*line = append(*line, []byte(suffix+" ")...)
		fmt.Print(suffix + " ")
	default:
		prefix := longestCommonPrefix(matches)

		if len(prefix) > len(*line) {
			suffix := prefix[len(*line):]
			*line = append(*line, []byte(suffix)...)
			fmt.Print(suffix)
		} else {
			if !s.hasPressedTab {
				fmt.Print("\a")
				s.hasPressedTab = !s.hasPressedTab
				return true
			}

			fmt.Print("\r\n")
			os.Stdout.Write([]byte(strings.Join(matches, "  ")))
			fmt.Print("\r\n")
			fmt.Print(s.prompt, string(*line))
			s.hasPressedTab = false
			return true
		}
	}
	return skip
}

func (s *Shell) completeFile(line *[]byte) {
	// clearly completing a file
	// we  have to complete the last argument so we can look to get all the  bytes untill
	// a space. If done correctly we should invoke the lexer and get the actual path considering thee "" and ''
	// but this is fine for now and easy to replace in a future
	arg, _ := getArgument(string(*line))
	matches := s.getFilesMatches(arg)

	switch len(matches) {
	case 0:
		fmt.Print("\a")
	case 1:
		suffix := matches[0][len(arg):]
		if !strings.HasSuffix(matches[0], "/") {
			suffix += " "
		}

		*line = append(*line, []byte(suffix)...)
		fmt.Print(suffix)
	default:
		prefix := longestCommonPrefix(matches)

		toCompare := ""
		if strings.Contains(arg, "/") {
			toCompare = arg[strings.LastIndex(arg, "/")+1:]
		} else {
			toCompare = arg
		}

		// fmt.Println("")
		// fmt.Println(arg)
		// fmt.Println(matches)
		// fmt.Println(toCompare)
		if len(prefix) > len(toCompare) {
			suffix := prefix[len(arg):]
			*line = append(*line, []byte(suffix)...)
			fmt.Print(suffix)
		} else {
			if !s.hasPressedTab {
				fmt.Print("\a")
				s.hasPressedTab = !s.hasPressedTab
				return
			}

			fmt.Print("\r\n")
			// this is ugly code but if we are on a dir we shouldnt print the relative or absolute
			// path so we do a small cleanup on here...
			// there are better solutions but i must keep going for now

			if strings.Contains(arg, "/") {
				cleanUpPaths(matches)
			}
			os.Stdout.Write([]byte(strings.Join(matches, "  ")))
			fmt.Print("\r\n")
			fmt.Print(s.prompt, string(*line))
			s.hasPressedTab = false
			return
		}
	}
}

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
