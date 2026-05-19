package main

import (
	"bytes"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestFilterPackagesExcludesNpmCorepack(t *testing.T) {
	raw := []byte(`{
		"name": "global",
		"dependencies": {
			"npm":      {"version": "10.0.0"},
			"corepack": {"version": "0.20.0"},
			"tsx":      {"version": "4.0.0"},
			"prettier": {"version": "3.0.0"}
		}
	}`)
	got, err := filterPackages(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"prettier", "tsx"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFilterPackagesEmpty(t *testing.T) {
	raw := []byte(`{"name":"global"}`)
	got, err := filterPackages(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got %v", got)
	}
}

func TestFilterPackagesInvalidJSON(t *testing.T) {
	raw := []byte(`not json`)
	if _, err := filterPackages(raw); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestFilterPackagesOnlyExcluded(t *testing.T) {
	raw := []byte(`{
		"dependencies": {
			"npm":      {"version": "10.0.0"},
			"corepack": {"version": "0.20.0"}
		}
	}`)
	got, err := filterPackages(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got %v", got)
	}
}

func TestRunMissingArg(t *testing.T) {
	var buf bytes.Buffer
	err := run(nil, &buf)
	if err == nil {
		t.Fatal("expected error for missing arg, got nil")
	}
	if !strings.Contains(buf.String(), "Usage:") {
		t.Fatalf("expected usage to be printed, got: %q", buf.String())
	}
}

func TestNpmBinResolves(t *testing.T) {
	// PATH に npm が存在しない CI 環境ではスキップする。
	// 存在する場合は絶対パスが返り、末尾が想定するバイナリ名であることのみ検証する。
	path, err := npmBin()
	if err != nil {
		t.Skipf("npm not available in PATH: %v", err)
	}
	if path == "" {
		t.Fatal("npmBin() returned empty path with nil error")
	}
	if runtime.GOOS == "windows" {
		// Windows では npm.cmd か npm のどちらかに解決される
		if !strings.HasSuffix(strings.ToLower(path), "npm.cmd") &&
			!strings.HasSuffix(strings.ToLower(path), "npm.exe") &&
			!strings.HasSuffix(strings.ToLower(path), "npm") {
			t.Fatalf("unexpected npm path on Windows: %q", path)
		}
	} else {
		if !strings.HasSuffix(path, "npm") {
			t.Fatalf("expected path to end with 'npm', got %q", path)
		}
	}
}

func TestListPackagesCmdUsesBareNpmName(t *testing.T) {
	cmd := listPackagesCmd("20.11.0")
	// Expected shape: fnm exec --using=20.11.0 <npmName> list -g --depth=0 --json
	want := []string{"fnm", "exec", "--using=20.11.0", npmCommandName(), "list", "-g", "--depth=0", "--json"}
	if !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("cmd.Args = %v, want %v", cmd.Args, want)
	}
	// Regression guard: never hand fnm exec an absolute path (which on both
	// Windows and Unix pins npm to the current shell's Node version).
	npmArg := cmd.Args[3]
	if strings.ContainsAny(npmArg, `\/:`) {
		t.Fatalf("npm arg %q must be a bare name, not a resolved path", npmArg)
	}
}

func TestRunVersionFlag(t *testing.T) {
	for _, flag := range []string{"--version", "-v"} {
		t.Run(flag, func(t *testing.T) {
			var buf bytes.Buffer
			if err := run([]string{flag}, &buf); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.TrimSpace(buf.String()) != version {
				t.Fatalf("expected %q, got %q", version, buf.String())
			}
		})
	}
}

func TestRunHelpFlag(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		t.Run(flag, func(t *testing.T) {
			var buf bytes.Buffer
			if err := run([]string{flag}, &buf); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(buf.String(), "Usage:") {
				t.Fatalf("expected usage banner, got %q", buf.String())
			}
		})
	}
}

func TestRunExtraArgs(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"20.0.0", "extra"}, &buf)
	if err == nil {
		t.Fatal("expected error for extra args, got nil")
	}
	if !strings.Contains(err.Error(), "unexpected extra arguments") {
		t.Fatalf("expected error to mention extra arguments, got: %v", err)
	}
	if !strings.Contains(buf.String(), "Usage:") {
		t.Fatalf("expected usage to be printed, got: %q", buf.String())
	}
}
