package main

import (
	"go/ast"
	"go/types"
	"path"
	"strconv"
	"strings"
)

// Normalize the parsed syntax in place. The scanner never type checks these
// files, so the signature can include C types without requiring native headers.
func signature(file *ast.File, decl *ast.FuncDecl) string {
	imports := map[string]string{}
	for _, spec := range file.Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		name := path.Base(p)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[name] = strings.Replace(p, "github.com/JSYoo5B/ceph-client-go/compat/", "github.com/ceph/go-ceph/", 1)
	}
	ast.Inspect(decl.Type, func(node ast.Node) bool {
		switch t := node.(type) {
		case *ast.SelectorExpr:
			if id, ok := t.X.(*ast.Ident); ok && imports[id.Name] != "" {
				id.Name = imports[id.Name]
			}
		case *ast.FuncType:
			stripNames(t.Params)
			stripNames(t.Results)
		}
		return true
	})
	recv := ""
	if decl.Recv != nil {
		recv = "(" + types.ExprString(decl.Recv.List[0].Type) + ") "
	}
	return recv + types.ExprString(decl.Type)
}

func stripNames(fields *ast.FieldList) {
	if fields == nil {
		return
	}
	var list []*ast.Field
	for _, f := range fields.List {
		for range max(1, len(f.Names)) {
			list = append(list, &ast.Field{Type: f.Type})
		}
	}
	fields.List = list
}
