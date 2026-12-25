package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestInstalledGatewayLifecycleEntrypoints(t *testing.T) {
	t.Parallel()
	_, source, _, found := runtime.Caller(0)
	if !found {
		t.Fatal("resolve lifecycle test source")
	}
	root := filepath.Dir(filepath.Dir(source))
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	application, err := os.MkdirTemp(workspace, "Application source ")
	if err != nil {
		t.Fatal(err)
	}
	lifecycleWriteFixture(t, filepath.Join(application, "Makefile"), string(makefile))
	initialize := exec.CommandContext(t.Context(), "git", "init", "--quiet", "--initial-branch=master", application)
	if output, err := initialize.CombinedOutput(); err != nil {
		t.Fatalf("initialize lifecycle fixture: %v\n%s", err, output)
	}
	stub := filepath.Join(workspace, "gateway.go")
	lifecycleWriteFixture(t, stub, `package main
import ("encoding/json"; "os")
func main() {
 json.NewEncoder(os.Stdout).Encode(os.Args[1:])
 if os.Getenv("LIFECYCLE_FAIL") == "yes" { os.Exit(37) }
}
`)
	gateway := filepath.Join(workspace, "Gateway executable")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", gateway, stub)
	build.Dir = workspace
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build Gateway boundary fixture: %v\n%s", err, output)
	}
	invoke := func(operation, executable string, fail bool) ([]byte, error) {
		command := exec.CommandContext(t.Context(), "make", "--silent", "--no-print-directory", "-C", application,
			operation, "FWD_EXECUTABLE="+executable, "MPRLAB_GOVERNOR_EXECUTABLE=/usr/bin/true")
		command.Env = os.Environ()
		if fail {
			command.Env = append(command.Env, "LIFECYCLE_FAIL=yes")
		}
		return command.CombinedOutput()
	}
	assertInvocation := func(output []byte, operation string) {
		t.Helper()
		var arguments []string
		if err := json.Unmarshal(bytes.SplitN(output, []byte("\n"), 2)[0], &arguments); err != nil {
			t.Fatalf("decode Gateway arguments: %v\n%s", err, output)
		}
		if expected := []string{operation, "--app-root", application}; !reflect.DeepEqual(arguments, expected) {
			t.Fatalf("Gateway arguments = %q; want %q", arguments, expected)
		}
	}
	for _, operation := range []string{"release", "publish", "deploy"} {
		output, err := invoke(operation, gateway, false)
		if err != nil {
			t.Fatalf("run lifecycle %s: %v\n%s", operation, err, output)
		}
		assertInvocation(output, operation)
		output, err = invoke(operation, gateway, true)
		if err == nil {
			t.Fatalf("Gateway failure reported %s success: %s", operation, output)
		}
		assertInvocation(output, operation)
	}
	if output, err := invoke("deploy", filepath.Join(workspace, "absent gateway"), false); err == nil {
		t.Fatalf("missing Gateway reported deployment success: %s", output)
	}
}

func lifecycleWriteFixture(t *testing.T, path, content string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(content); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
