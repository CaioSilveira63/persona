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
		err = runAdmin(args[1:])
	default:
		err = cli.Run(args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "persona:", err)
		os.Exit(1)
	}
}

func runAdmin(args []string) error {
	privateFiles()
	loadInstalled()
	backups := openBackups()
	// Restoring is for when the database may not open, too.
	if done, err := admin.Restore(backups, args); done {
		return err
	}
	db, err := openStore(backups)
	if err != nil {
		return err
	}
	defer db.Close()
	return admin.Run(db, backups, args)
}
