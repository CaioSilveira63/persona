package cli

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/CaioSilveira63/persona/internal/server"
)

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// runEnv replaces this process with the program, with secrets only in its
// environment.
func runEnv(c config, args []string) error {
	usageErr := errors.New("usage: persona run --env NAME=vault:<name> ... -- program [args]")
	var pairs [][2]string
	for len(args) > 0 && args[0] != "--" {
		spec := ""
		switch {
		case args[0] == "--env" && len(args) > 1:
			spec, args = args[1], args[2:]
		case strings.HasPrefix(args[0], "--env="):
			spec, args = args[0][len("--env="):], args[1:]
		default:
			return usageErr
		}
		name, ref, ok := strings.Cut(spec, "=")
		if !ok || !envName.MatchString(name) || !strings.HasPrefix(ref, "vault:") {
			return usageErr
		}
		pairs = append(pairs, [2]string{name, ref})
	}
	if len(args) < 2 || len(pairs) == 0 {
		return usageErr
	}
	program, err := exec.LookPath(args[1])
	if err != nil {
		return err
	}
	env := os.Environ()
	for _, p := range pairs {
		var r server.Reply
		if err := c.request(http.MethodPost, "/api/secret", map[string]any{"ref": p[1]}, &r); err != nil {
			return fmt.Errorf("%s: %w", p[1], err)
		}
		env = setEnv(env, p[0], r.Output)
	}
	return syscall.Exec(program, args[1:], env)
}

// setEnv replaces name. Appending alone would leave an inherited value first,
// and programs read the first one.
func setEnv(env []string, name, value string) []string {
	env = slices.DeleteFunc(env, func(kv string) bool { return strings.HasPrefix(kv, name+"=") })
	return append(env, name+"="+value)
}
