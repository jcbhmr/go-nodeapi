package nodeapi_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/jcbhmr/go-nodeapi/v9/internal/dedent"
)

func findUp(target string, startDir string) (path string, found bool, err error) {
	currDir, err := filepath.Abs(startDir)
	if err != nil {
		return "", false, err
	}
	for {
		if currDir == filepath.Dir(currDir) {
			return "", false, nil
		}
		targetPath := filepath.Join(currDir, target)
		_, err := os.Stat(targetPath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				currDir = filepath.Dir(currDir)
				continue
			} else {
				return "", false, err
			}
		}
		return targetPath, true, nil
	}
}

var modRoot = func() string {
	modPath, found, err := findUp("go.mod", "")
	if err != nil {
		panic(err)
	}
	if !found {
		panic("go.mod not found")
	}
	return modPath
}()

func tChdirFS(t *testing.T, fsys fstest.MapFS) {
	t.Helper()
	t.Chdir(t.TempDir())
	err := os.CopyFS("", fsys)
	if err != nil {
		t.Fatal(err)
	}
}

func tRun(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if cmd.Stdout == nil {
		cmd.Stdout = t.Output()
	}
	if cmd.Stderr == nil {
		cmd.Stderr = t.Output()
	}
	t.Logf("$ %v", cmd)
	err := cmd.Run()
	if err != nil {
		t.Fatal(err)
	}
}

func TestHelloWorld(t *testing.T) {
	tChdirFS(t, fstest.MapFS{
		"go.mod": &fstest.MapFile{Data: fmt.Appendf(nil, dedent.Dedent(`
			module hello-world.test
			go 1.25.0
			require github.com/jcbhmr/go-nodeapi/v9 v9.0.0
			replace github.com/jcbhmr/go-nodeapi/v9 => %s
		`), modRoot)},
		"main.go": &fstest.MapFile{Data: []byte(dedent.Dedent(`
			package main
			import "github.com/jcbhmr/go-nodeapi/v9"
			func main() {}
			func init() {
				fmt.Println("Hello, Alan Turing!")
			}
		`))},
		"package.json": &fstest.MapFile{Data: []byte(`{"type":"module"}`)},
		"main.js": &fstest.MapFile{Data: []byte(dedent.Dedent(`
			#!/usr/bin/env node
			import * as module from "node:module"
			const require = module.createRequire(import.meta.url)
			const helloWorld = require("./hello-world.node")
			console.log("./hello-world.node: %o", helloWorld)
		`))},
	})
	tRun(t, exec.Command("go", "build", "-buildmode", "c-shared", "-o", "hello-world.node"))
	tRun(t, exec.Command("node", "main.js"))
}
