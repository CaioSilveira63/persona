package local

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

const (
	firstPort = 8080
	lastPort  = 8099
)

// Install sets Persona up, or updates and restarts it, and opens it in the
// browser. Running it again is safe.
func Install() error {
	if os.Geteuid() == 0 {
		return errors.New("run this as your own user, without sudo")
	}
	program, err := os.Executable()
	if err != nil {
		return err
	}
	if program, err = filepath.EvalSymlinks(program); err != nil {
		return err
	}
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := prepare(dir); err != nil {
		return err
	}
	if err := Load(dir); err != nil {
		return err
	}
	if err := startService(program, dir); err != nil {
		return fmt.Errorf("%w\nPersona is ready but could not be started for you. To run it yourself: %s serve %q", err, program, dir)
	}
	base := os.Getenv("PERSONA_BASE_URL")
	ready, err := wait(os.Getenv("PERSONA_LISTEN"), base)
	if err != nil {
		return fmt.Errorf("%w; to see why: %s", err, logHint(dir))
	}
	fmt.Printf("\nPersona is running at %s and starts when you log in.\n", base)
	fmt.Printf("Your data is in %s\nBack up that folder: it also holds the key of your vault.\n\n", dir)
	address := base
	if ready {
		fmt.Println("Open it in your browser:")
	} else {
		// After the #, so the code is never sent in an address.
		address += "/setup#" + os.Getenv("PERSONA_SETUP_CODE")
		fmt.Println("Open this link to choose your username and password:")
	}
	fmt.Println("  " + address)
	openBrowser(address)
	return nil
}

// Uninstall removes the service and keeps the data.
func Uninstall() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := stopService(); err != nil {
		return err
	}
	fmt.Printf("Persona no longer runs. Your data is still in %s\n", dir)
	return nil
}

// wait returns once the server at listen answers, and whether its user exists.
func wait(listen, base string) (ready bool, err error) {
	public, err := url.Parse(base)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequest(http.MethodGet, "http://"+listen+"/setup", nil)
	if err != nil {
		return false, err
	}
	req.Host = public.Host // any other address redirects there
	client := http.Client{
		Timeout:       2 * time.Second,
		Transport:     &http.Transport{}, // HTTP_PROXY never applies
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	for range 60 {
		res, err := client.Do(req)
		if err == nil {
			res.Body.Close()
			return res.StatusCode != http.StatusOK, nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false, errors.New("Persona did not start")
}

// freePort finds a port nobody uses. Listening is not enough to tell: on macOS
// it can succeed next to a program that listens on every address.
func freePort() (int, error) {
	for port := firstPort; port <= lastPort; port++ {
		if c, err := net.DialTimeout("tcp", "localhost:"+strconv.Itoa(port), time.Second); err == nil {
			c.Close()
			continue
		}
		l, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if err == nil {
			l.Close()
			return port, nil
		}
	}
	return 0, fmt.Errorf("ports %d to %d are all in use", firstPort, lastPort)
}

// openBrowser does its best: the address was already printed.
func openBrowser(address string) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	} else if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	exec.Command(name, address).Start()
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", name, args[0], err, out)
	}
	return nil
}
