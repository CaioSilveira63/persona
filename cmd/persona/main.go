// Command persona is the server, its admin tool and the remote CLI.
package main

import (
	"fmt"
	"os"

	"github.com/CaioSilveira63/persona/internal/admin"
	"github.com/CaioSilveira63/persona/internal/cli"
)

func main() {
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 1 && args[0] == "serve":
		err = serve()
	case len(args) == 1 && args[0] == "healthcheck":
		err = healthcheck(env("PERSONA_LISTEN", defaultListen))
	case len(args) > 0 && args[0] == "admin":
		db, openErr := openStore()
		if err = openErr; err == nil {
			err = admin.Run(db, args[1:])
			db.Close()
		}
	default:
		err = cli.Run(args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "persona:", err)
		os.Exit(1)
	}
}
