//go:build ignore

// Copies QuickJS and the support code it needs from modernc.org into this module, changing only package paths.
//
//	go run copy.go          write the copy
//	go run copy.go -check   fail if the copy differs from what this script writes
//
// To upgrade: change the version of modernc.org/libquickjs below, run it, then run the tests. The versions of libc and
// memory are the ones that libquickjs release asks for.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const (
	upstream = "modernc.org/libquickjs"
	version  = "v0.16.0"
	module   = "pocketone.dev/quickjs"
)

// Where each upstream module goes. Everything else it imports stays an ordinary dependency in go.mod.
var moved = []struct{ from, dir string }{
	{upstream, "."},
	{"modernc.org/libc", "libc"},
	{"modernc.org/memory", "internal/memory"},
}

// Every platform libquickjs is translated for.
var targets = []string{
	"darwin/amd64", "darwin/arm64",
	"freebsd/386", "freebsd/amd64", "freebsd/arm", "freebsd/arm64",
	"linux/386", "linux/amd64", "linux/arm", "linux/arm64", "linux/loong64", "linux/ppc64le", "linux/riscv64", "linux/s390x",
	"netbsd/amd64", "openbsd/amd64",
	"windows/386", "windows/amd64", "windows/arm64",
}

// Files kept from each module besides its code.
var notices = []string{"LICENSE", "LICENSE-LIBQUICKJS", "LICENSE-3RD-PARTY.md", "AUTHORS", "CONTRIBUTORS"}

// Files at the top of this repo that are ours, not copied.
var ours = map[string]bool{"copy.go": true, "quickjs_test.go": true}

type pkg struct {
	ImportPath, Dir                     string
	GoFiles, SFiles, HFiles, EmbedFiles []string
	Module                              *struct{ Path, Version, Dir string }
}

func main() {
	check := flag.Bool("check", false, "compare instead of writing")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, "copy:", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	if b, err := os.ReadFile("go.mod"); err != nil || !bytes.Contains(b, []byte("module "+module)) {
		return errors.New("run it from the root of " + module)
	}
	tmp, err := os.MkdirTemp("", "quickjs-copy")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	// A throwaway module that asks for the upstream release, so Go downloads and verifies it.
	src := filepath.Join(tmp, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		return err
	}
	gomod := fmt.Sprintf("module src\n\ngo 1.26.0\n\nrequire %s %s\n", upstream, version)
	if err := os.WriteFile(filepath.Join(src, "go.mod"), []byte(gomod), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(src, "src.go"), []byte("package src\n\nimport _ \""+upstream+"\"\n"), 0o644); err != nil {
		return err
	}

	files := map[string][]byte{} // path in this repo -> contents
	deps := map[string]string{}  // other modules -> version
	for _, t := range targets {
		pkgs, err := list(src, t)
		if err != nil {
			return fmt.Errorf("%s: %w", t, err)
		}
		n := 0
		for _, p := range pkgs {
			if p.Module == nil || p.Module.Path == "src" {
				continue
			}
			to, ok := place(p.ImportPath, p.Module.Path)
			if !ok {
				deps[p.Module.Path] = p.Module.Version
				continue
			}
			deps["copied "+p.Module.Path] = p.Module.Version
			for _, group := range [][]string{p.GoFiles, p.SFiles, p.HFiles, p.EmbedFiles} {
				for _, name := range group {
					if err := add(files, filepath.Join(p.Dir, name), path.Join(to, name)); err != nil {
						return err
					}
					n++
				}
			}
			root, _ := place(p.Module.Path, p.Module.Path)
			for _, name := range notices {
				if err := add(files, filepath.Join(p.Module.Dir, name), path.Join(root, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
		}
		fmt.Printf("%-14s %d files\n", t, n)
	}

	var out strings.Builder
	out.WriteString("Copied by copy.go, with only the package paths changed:\n\n")
	for _, m := range moved {
		fmt.Fprintf(&out, "%s %s -> %s\n", m.from, deps["copied "+m.from], path.Join(module, m.dir))
	}
	files["UPSTREAM"] = []byte(out.String())

	have, err := existing()
	if err != nil {
		return err
	}
	if check {
		return compare(files, have)
	}
	for _, name := range have {
		if _, ok := files[name]; !ok {
			if err := os.Remove(name); err != nil {
				return err
			}
		}
	}
	for name, b := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, b, 0o644); err != nil {
			return err
		}
	}
	// The other dependencies, at the versions the upstream release uses.
	args := []string{"mod", "edit"}
	for m, v := range deps {
		if !strings.HasPrefix(m, "copied ") {
			args = append(args, "-require="+m+"@"+v)
		}
	}
	if _, err := goCmd(".", nil, args...); err != nil {
		return err
	}
	if _, err := goCmd(".", nil, "mod", "tidy"); err != nil {
		return err
	}
	fmt.Printf("wrote %d files\n", len(files))
	return nil
}

// place says where a package goes in this repo, if its module is one that is copied.
func place(importPath, mod string) (string, bool) {
	for _, m := range moved {
		if m.from == mod {
			return path.Join(m.dir, strings.TrimPrefix(importPath, mod)), true
		}
	}
	return "", false
}

func add(files map[string][]byte, from, to string) error {
	if _, ok := files[to]; ok {
		return nil
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	switch path.Ext(to) {
	case ".go", ".s":
		b = rename(b)
	}
	files[to] = b
	return nil
}

// rename changes the paths of the copied packages in imports, import comments and assembly symbols.
func rename(b []byte) []byte {
	asm := strings.NewReplacer(".", "·", "/", "∕")
	for _, m := range moved {
		to := path.Join(module, m.dir)
		b = bytes.ReplaceAll(b, []byte(`"`+m.from+`"`), []byte(`"`+to+`"`))
		b = bytes.ReplaceAll(b, []byte(`"`+m.from+`/`), []byte(`"`+to+`/`))
		b = bytes.ReplaceAll(b, []byte(asm.Replace(m.from)+"·"), []byte(asm.Replace(to)+"·"))
	}
	return b
}

// existing lists the copied files that are here now.
func existing() ([]string, error) {
	var out []string
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		p = filepath.ToSlash(p)
		if d.IsDir() {
			if p == ".git" || p == ".github" {
				return fs.SkipDir
			}
			return nil
		}
		top := !strings.Contains(p, "/")
		if top && (ours[p] || (path.Ext(p) != ".go" && path.Ext(p) != ".s" && !notice(p))) {
			return nil
		}
		out = append(out, p)
		return nil
	})
	return out, err
}

func notice(p string) bool {
	for _, n := range notices {
		if n == p {
			return true
		}
	}
	return p == "UPSTREAM"
}

func compare(files map[string][]byte, have []string) error {
	bad := 0
	for _, name := range have {
		if _, ok := files[name]; !ok {
			fmt.Println("not from upstream:", name)
			bad++
		}
	}
	for name, want := range files {
		if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, want) {
			fmt.Println("differs from upstream:", name)
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d files differ; never edit the copy, run go run copy.go", bad)
	}
	fmt.Printf("all %d files match upstream\n", len(files))
	return nil
}

func list(dir, target string) ([]pkg, error) {
	goos, goarch, _ := strings.Cut(target, "/")
	out, err := goCmd(dir, []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"},
		"list", "-mod=mod", "-deps", "-json=ImportPath,Dir,GoFiles,SFiles,HFiles,EmbedFiles,Module", upstream)
	if err != nil {
		return nil, err
	}
	var pkgs []pkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkg
		if err := dec.Decode(&p); err == io.EOF {
			return pkgs, nil
		} else if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, p)
	}
}

func goCmd(dir string, env []string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "GOWORK=off", "GOFLAGS="), env...)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}
