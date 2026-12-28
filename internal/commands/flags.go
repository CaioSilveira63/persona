package commands

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// flags is a parsed argument list.
type flags struct {
	bools  map[string]bool
	values map[string]string
	args   []string
}

// parseFlags accepts only the named options. Single letters may be grouped
// (-in) and take attached values (-n5). "--" ends the options.
func parseFlags(args []string, bools, values string) (flags, error) {
	f := flags{bools: map[string]bool{}, values: map[string]string{}}
	isBool, isValue := set(bools), set(values)
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			f.args = append(f.args, args[i+1:]...)
			break
		}
		if len(a) < 2 || a[0] != '-' {
			f.args = append(f.args, a)
			continue
		}
		name := strings.TrimPrefix(a[1:], "-")
		if key, val, ok := strings.Cut(name, "="); ok && isValue[key] {
			f.values[key] = val
			continue
		}
		if isBool[name] {
			f.bools[name] = true
			continue
		}
		if isValue[name] {
			if i+1 >= len(args) {
				return f, fmt.Errorf("option %s needs a value", a)
			}
			i++
			f.values[name] = args[i]
			continue
		}
		if strings.HasPrefix(a, "--") {
			return f, fmt.Errorf("unknown option %s", a)
		}
		for j := 0; j < len(name); j++ {
			c := string(name[j])
			if isBool[c] {
				f.bools[c] = true
			} else if isValue[c] && j+1 < len(name) {
				f.values[c] = name[j+1:]
				break
			} else if isValue[c] && i+1 < len(args) {
				i++
				f.values[c] = args[i]
			} else {
				return f, fmt.Errorf("unknown option -%s", c)
			}
		}
	}
	return f, nil
}

func set(list string) map[string]bool {
	m := map[string]bool{}
	for _, s := range strings.Fields(list) {
		m[s] = true
	}
	return m
}

func (f flags) number(name string, def int) (int, error) {
	v, ok := f.values[name]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || strings.HasPrefix(v, "+") {
		return 0, errors.New("-" + name + " needs a non-negative number")
	}
	return n, nil
}
