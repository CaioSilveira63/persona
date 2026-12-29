// Command persona is the server, its admin tool and the remote CLI.
package main

import (
	"fmt"
	"os"

	"github.com/CaioSilveira63/persona/internal/admin"
	"github.com/CaioSilveira63/persona/internal/cli"
	"github.com/CaioSilveira63/persona/internal/local"
)

// loadInstalled points the admin commands at the Persona installed for this
// user, unless a database was chosen.
func loadInstalled() {
	if os.Getenv("PERSONA_DB") != "" {
		return
	}
	if dir, err := local.Dir(); err == nil {
		local.Load(dir) // absent in a container
	}
}

func main() {
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 1 && args[0] == "serve":
		err = serve()
	case len(args) == 2 && args[0] == "serve":
		if err = local.Load(args[1]); err == nil {
			err = serve()
		}
	case len(args) == 1 && args[0] == "install":
		privateFiles()
		err = local.Install()
	case len(args) == 1 && args[0] == "uninstall":
		err = local.Uninstall()
	case len(args) == 1 && args[0] == "healthcheck":
		err = healthcheck(env("PERSONA_LISTEN", defaultListen))
	case len(args) > 0 && args[0] == "admin":
		loadInstalled()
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
