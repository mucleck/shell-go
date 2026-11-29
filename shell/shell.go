package shell

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/term"
)

type Shell struct {
	path          string
	prompt        string
	builtin       builtins
	hasPressedTab bool
}

type Command struct {
	shell     *Shell
	name      string
	args      []string
	redirects fds
}

type fds struct {
	stdout *os.File
	stdin  *os.File
	stderr *os.File
}

var (
	ErrPathNotFound = errors.New("cannot find path")
	ErrPwdNotFound  = errors.New("cant get current working dir, weird")
	ErrNoToken      = errors.New("nothing entered or cant parse it")
)

const messageCommandNotFound = "command not found"

func New() *Shell {
	s := Shell{
		path:   os.Getenv("PATH"),
		prompt: "$ ",
		builtin: builtins{
			"echo": echoCommand,
			"type": typeCommand,
			"pwd":  pwdCommand,
			"cd":   cdCommand,
			"exit": func(*Command) {},
		},
	}

	return &s
}

const (
	keyEnter = '\n'
	keyCtrlC = 0x03
	keyTab   = '\t'
)

func (s *Shell) Run() error {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var line []byte
	buf := make([]byte, 1)

	fmt.Print(s.prompt)

	for {
		_, err := os.Stdin.Read(buf)
		if err != nil {
			break
		}

		key := buf[0]

		switch key {
		case '\r', '\n':
			fmt.Print("\r\n")

			if strings.TrimSpace(string(line)) == "exit" {
				return nil
			}

			// evita problemas volviendo al modo anterioir  a raw para fallos con stdin y out
			if err := term.Restore(int(os.Stdin.Fd()), oldState); err != nil {
				return err
			}

			s.parseAndExecuteCommand(string(line))
			line = nil

			// Volver a activar modo raw
			if _, err := term.MakeRaw(int(os.Stdin.Fd())); err != nil {
				return err
			}

			fmt.Print(s.prompt)

		case keyCtrlC:
			fmt.Print("\r\n")
			line = nil
			fmt.Print(s.prompt)
		case keyTab:
			if completingCommand(line) {
				matches := s.getCommandMatches(string(line))

				switch len(matches) {
				case 0:
					fmt.Print("\a")
				case 1:
					suffix := matches[0][len(line):]
					line = append(line, []byte(suffix+" ")...)
					fmt.Print(suffix + " ")
				default:
					prefix := longestCommonPrefix(matches)

					if len(prefix) > len(line) {
						suffix := prefix[len(line):]
						line = append(line, []byte(suffix)...)
						fmt.Print(suffix)
					} else {
						if !s.hasPressedTab {
							fmt.Print("\a")
							s.hasPressedTab = !s.hasPressedTab
							continue
						}

						fmt.Print("\r\n")
						os.Stdout.Write([]byte(strings.Join(matches, "  ")))
						fmt.Print("\r\n")
						fmt.Print(s.prompt, string(line))
						s.hasPressedTab = false
						continue
					}
				}

				s.hasPressedTab = false
			} else {
				// clearly completing a file
				// we  have to complete the last argument so we can look to get all the  bytes untill
				// a space. If done correctly we should invoke the lexer and get the actual path considering thee "" and ''
				// but this is fine for now and easy to replace in a future
				arg, _ := getArgument(string(line))
				matches := s.getFilesMatches(arg)

				switch len(matches) {
				case 0:
					fmt.Print("\a")
				case 1:
					suffix := matches[0][len(arg):]
					if !strings.HasSuffix(matches[0], "/") {
						suffix += " "
					}

					line = append(line, []byte(suffix)...)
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
						line = append(line, []byte(suffix)...)
						fmt.Print(suffix)
					} else {
						if !s.hasPressedTab {
							fmt.Print("\a")
							s.hasPressedTab = !s.hasPressedTab
							continue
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
						fmt.Print(s.prompt, string(line))
						s.hasPressedTab = false
						continue
					}
				}
			}
		case 0x7f, 0x08:
			// Backspace
			if len(line) > 0 {
				line = line[:len(line)-1]
				fmt.Print("\b \b")
			}
		default:
			line = append(line, key)
			_, err := os.Stdout.Write(buf)
			if err != nil {
				log.Print("welp")
			}
		}

	}

	return nil
}

func (s *Shell) parseAndExecuteCommand(input string) {
	name, args, redirects, err := parse(strings.NewReader(input))
	if err != nil {
		log.Println(err)
	}

	command := Command{
		shell:     s,
		name:      name,
		args:      args,
		redirects: redirects,
	}

	handleCommand(command)
}

func (s *Shell) isBuiltin(name string) bool {
	_, ok := s.builtin[name]
	return ok
}

func (c *Command) commandExistsInPath(name string) string {
	directories := strings.SplitSeq(c.shell.path, string(os.PathListSeparator))
	for dir := range directories {
		commandWithDir := filepath.Join(dir, name)
		// check file info in dir
		file, err := os.Stat(commandWithDir)
		if err != nil {
			continue
		}

		if strings.Contains(file.Mode().Perm().String(), "x") {
			return commandWithDir
		}
	}
	return ""
}

func handleCommand(c Command) bool {
	switch {
	case c.name == "exit":
		return true
	case c.shell.isBuiltin(c.name):
		c.shell.builtin[c.name](&c)
	case c.commandExistsInPath(c.name) != "":
		c.runCommand()
	default:
		fmt.Printf("%s: %s\r\n", c.name, messageCommandNotFound)
	}
	return false
}

func (c *Command) runCommand() {
	cmd := exec.Command(c.name, c.args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = c.redirects.stdin, c.redirects.stdout, c.redirects.stderr
	if err := cmd.Run(); err != nil {
		//
	}
}
