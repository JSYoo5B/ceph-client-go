// Command compatcheck compares exported declaration names without linking Ceph.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

type symbols map[string]bool

func receiver(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return receiver(e.X)
	case *ast.IndexExpr:
		return receiver(e.X)
	case *ast.IndexListExpr:
		return receiver(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}

func collect(file *ast.File, names symbols) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			name := "func " + d.Name.Name
			if d.Recv != nil {
				r := receiver(d.Recv.List[0].Type)
				if !ast.IsExported(r) {
					continue
				}
				name = "method " + r + "." + d.Name.Name
			}
			names[name] = true
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						names["type "+s.Name.Name] = true
					}
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if id.IsExported() {
							names[d.Tok.String()+" "+id.Name] = true
						}
					}
				}
			}
		}
	}
}

func scan(root string) (map[string]symbols, error) {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "linux", "amd64", true
	sets := map[string]symbols{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "internal" || name == "vendor" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		dir := filepath.Dir(path)
		ok, err := ctx.MatchFile(dir, name)
		if err != nil || !ok {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		pkg, err := filepath.Rel(root, dir)
		if err != nil {
			return err
		}
		pkg = filepath.ToSlash(pkg)
		if sets[pkg] == nil {
			sets[pkg] = symbols{}
		}
		collect(f, sets[pkg])
		return nil
	})
	return sets, err
}

func main() {
	list := flag.Bool("list", false, "print each name and whether it is present")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: compatcheck [-list] <go-ceph source directory>")
	}
	upstream, err := scan(filepath.Clean(flag.Arg(0)))
	if err != nil {
		log.Fatal(err)
	}
	local, err := scan("compat")
	if err != nil {
		log.Fatal(err)
	}
	var matched, total int
	for _, pkg := range slices.Sorted(maps.Keys(upstream)) {
		names := upstream[pkg]
		if len(names) == 0 {
			continue
		}
		count := 0
		for _, name := range slices.Sorted(maps.Keys(names)) {
			state := "missing"
			if local[pkg][name] {
				count++
				state = "present"
			}
			if *list {
				fmt.Println(state, pkg, name)
			}
		}
		fmt.Printf("%-30s %4d / %4d\n", pkg, count, len(names))
		matched += count
		total += len(names)
	}
	if total == 0 {
		log.Fatal("no reference names found")
	}
	fmt.Printf("Matching names: %d / %d\n", matched, total)
}
