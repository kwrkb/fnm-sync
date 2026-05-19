package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sort"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "dev"

type npmList struct {
	Dependencies map[string]json.RawMessage `json:"dependencies"`
}

var excluded = map[string]bool{
	"npm":      true,
	"corepack": true,
}

func npmBin() (string, error) {
	candidates := []string{"npm"}
	if runtime.GOOS == "windows" {
		candidates = []string{"npm.cmd", "npm"}
	}
	var lastErr error
	for _, name := range candidates {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		} else {
			lastErr = err
		}
	}
	return "", fmt.Errorf("npm not found in PATH: %w", lastErr)
}

// npmCommandName returns the bare npm command to hand to `fnm exec`.
// We must NOT pass an absolute path resolved in the current shell: fnm's
// multishell exposes npm as a shim/symlink bound to the currently active
// Node version (on Windows a .cmd in the multishell dir, on Unix a symlink
// whose relative `lib/node_modules` lookup pins to the original version),
// so handing that path to `fnm exec --using=<other>` queries the wrong
// version's globals. Bare name lets fnm exec resolve npm inside the target
// installation.
func npmCommandName() string {
	if runtime.GOOS == "windows" {
		return "npm.cmd"
	}
	return "npm"
}

func listPackagesCmd(version string) *exec.Cmd {
	return exec.Command("fnm", "exec", "--using="+version,
		npmCommandName(), "list", "-g", "--depth=0", "--json")
}

func filterPackages(raw []byte) ([]string, error) {
	var list npmList
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	pkgs := make([]string, 0, len(list.Dependencies))
	for name := range list.Dependencies {
		if !excluded[name] {
			pkgs = append(pkgs, name)
		}
	}
	sort.Strings(pkgs)
	return pkgs, nil
}

func listPackages(version string) ([]string, error) {
	cmd := listPackagesCmd(version)
	out, err := cmd.Output()
	if err != nil {
		// npm list は extraneous/peer dep で exit 1 を返すが stdout は正規 JSON。
		// stdout が空でない場合のみパースを試行し、それ以外は stderr を含めて報告する。
		if exitErr, ok := err.(*exec.ExitError); !ok || len(out) == 0 {
			if ok {
				return nil, fmt.Errorf("fnm exec failed: %w: %s", err, string(exitErr.Stderr))
			}
			return nil, fmt.Errorf("fnm exec failed: %w", err)
		}
	}
	return filterPackages(out)
}

func installPackages(packages []string) error {
	npm, err := npmBin()
	if err != nil {
		return err
	}
	args := append([]string{"install", "-g"}, packages...)
	cmd := exec.Command(npm, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func usage(w io.Writer) {
	fmt.Fprint(w, `fnm-sync - sync global npm packages from one fnm Node version to the current one.

Usage:
  fnm-sync <source-version>
  fnm-sync --version
  fnm-sync --help

Example:
  fnm-sync 20.11.0
`)
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		usage(out)
		return fmt.Errorf("missing source version")
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Fprintln(out, version)
		return nil
	case "--help", "-h":
		usage(out)
		return nil
	}
	if len(args) > 1 {
		usage(out)
		return fmt.Errorf("unexpected extra arguments: %v", args[1:])
	}
	sourceVersion := args[0]
	fmt.Fprintf(out, "Listing global packages from Node %s ...\n", sourceVersion)
	pkgs, err := listPackages(sourceVersion)
	if err != nil {
		return err
	}
	if len(pkgs) == 0 {
		fmt.Fprintln(out, "No packages to install.")
		return nil
	}
	fmt.Fprintln(out, "Packages to install:")
	for _, p := range pkgs {
		fmt.Fprintf(out, "  - %s\n", p)
	}
	fmt.Fprintln(out, "Installing ...")
	return installPackages(pkgs)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "fnm-sync: %v\n", err)
		os.Exit(1)
	}
}
