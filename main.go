// goenvf parses .env files and prints the resolved key/value pairs.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// parse reads KEY=VALUE lines, skipping blanks and # comments.
func parse(path string) (map[string]string, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	env := map[string]string{}
	var order []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if _, seen := env[key]; !seen {
			order = append(order, key)
		}
		env[key] = val
	}
	return env, order, sc.Err()
}

func main() {
	export := flag.Bool("export", false, "prefix output with 'export ' for sourcing")
	flag.Parse()

	path := ".env"
	if args := flag.Args(); len(args) > 0 {
		path = args[0]
	}

	env, order, err := parse(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "goenvf:", err)
		os.Exit(1)
	}

	for _, k := range order {
		if *export {
			fmt.Printf("export %s=%q\n", k, env[k])
		} else {
			fmt.Printf("%s=%s\n", k, env[k])
		}
	}
}
