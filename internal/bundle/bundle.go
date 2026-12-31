// Package bundle inlines the parts of the local library used by a solution,
// producing a single file that a judge can compile.
package bundle

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/printer"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/packages"
)

// buildTag keeps the generated main from colliding with the original one in the
// same directory.
const buildTag = "//go:build ignore\n\n"

// decl is one package level declaration of the library.
type decl struct {
	pkg   *packages.Package
	node  ast.Decl // *ast.FuncDecl, or *ast.GenDecl holding only what belongs together
	order int
}

type bundler struct {
	decls   map[types.Object]*decl
	methods map[types.Object][]*decl // keyed by the receiver's type name
	inits   map[*types.Package][]*decl
	used    map[*decl]bool
	queue   []*decl
	rename  map[types.Object]string
}

// Bundle returns the self-contained source of the solution at path.
// Packages whose import path starts with libPrefix are inlined.
// Each inlined file is preceded by a comment telling where it is published, and
// those locations are also returned.
// It returns ok=false if the solution does not use the library at all.
func Bundle(path, libPrefix string) (src []byte, sources []Source, ok bool, err error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, false, err
	}
	fset := token.NewFileSet()
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
			packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
		Dir:  filepath.Dir(abs),
		Fset: fset,
	}, abs)
	if err != nil {
		return nil, nil, false, err
	}
	if len(pkgs) != 1 || len(pkgs[0].Syntax) != 1 {
		return nil, nil, false, fmt.Errorf("cannot load %s", path)
	}
	root := pkgs[0]

	var libs []*packages.Package
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if strings.HasPrefix(p.PkgPath, libPrefix) {
			libs = append(libs, p)
		}
	})
	if len(libs) == 0 {
		// Either no library is imported or loading failed; the compiler reports the latter.
		return nil, nil, false, nil
	}
	var errs []error
	for _, p := range append(libs, root) {
		for _, e := range p.Errors {
			errs = append(errs, e)
		}
	}
	if len(errs) > 0 {
		return nil, nil, false, errors.Join(errs...)
	}

	b := &bundler{
		decls:   map[types.Object]*decl{},
		methods: map[types.Object][]*decl{},
		inits:   map[*types.Package][]*decl{},
		used:    map[*decl]bool{},
		rename:  map[types.Object]string{},
	}
	for _, p := range libs {
		b.index(p, libPrefix)
	}

	file := root.Syntax[0]
	b.scan(root.TypesInfo, file)
	for i := 0; i < len(b.queue); i++ {
		b.scan(b.queue[i].pkg.TypesInfo, b.queue[i].node)
	}

	// Collect the standard library imports needed by the inlined code.
	imports := map[string]string{} // import path -> name in the output
	for _, s := range file.Imports {
		p, _ := strconv.Unquote(s.Path.Value)
		if s.Name != nil {
			imports[p] = s.Name.Name
		} else if obj, ok := root.TypesInfo.Implicits[s].(*types.PkgName); ok {
			imports[p] = obj.Name()
		}
	}

	selected := make([]*decl, 0, len(b.used))
	for d := range b.used {
		selected = append(selected, d)
	}
	slices.SortFunc(selected, func(x, y *decl) int { return x.order - y.order })

	var added []string
	for _, d := range selected {
		ast.Inspect(d.node, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			pn, ok := d.pkg.TypesInfo.Uses[id].(*types.PkgName)
			if !ok || strings.HasPrefix(pn.Imported().Path(), libPrefix) {
				return true
			}
			p := pn.Imported().Path()
			if name, ok := imports[p]; ok && name != "_" && name != "." {
				id.Name = name
			} else {
				imports[p] = pn.Imported().Name()
				id.Name = imports[p]
				added = append(added, p)
			}
			return true
		})
	}

	var body bytes.Buffer
	for _, d := range selected {
		b.apply(d.pkg.TypesInfo, d.node, libPrefix)
		var comments []*ast.CommentGroup
		for _, f := range d.pkg.Syntax {
			for _, c := range f.Comments {
				if c.Pos() >= start(d.node) && c.End() <= d.node.End() {
					comments = append(comments, c)
				}
			}
		}
		body.WriteString("\n")
		// Declarations are ordered by position, so those of a file are adjacent.
		if file := fset.Position(d.node.Pos()).Filename; len(sources) == 0 || sources[len(sources)-1].File != file {
			source := lookup(file)
			sources = append(sources, source)
			body.WriteString(source.comment() + "\n")
		}
		if err := printer.Fprint(&body, fset, &printer.CommentedNode{Node: d.node, Comments: comments}); err != nil {
			return nil, nil, false, err
		}
		body.WriteString("\n")
	}

	b.apply(root.TypesInfo, file, libPrefix)
	for _, s := range slices.Clone(file.Imports) {
		p, _ := strconv.Unquote(s.Path.Value)
		if !strings.HasPrefix(p, libPrefix) {
			continue
		}
		name := ""
		if s.Name != nil {
			name = s.Name.Name
		}
		astutil.DeleteNamedImport(fset, file, name, p)
	}
	slices.Sort(added)
	for _, p := range slices.Compact(added) {
		astutil.AddImport(fset, file, p)
	}

	var out bytes.Buffer
	out.WriteString(buildTag)
	if err := format.Node(&out, fset, file); err != nil {
		return nil, nil, false, err
	}
	out.Write(body.Bytes())
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, nil, false, fmt.Errorf("format bundled source: %w", err)
	}
	return formatted, sources, true, nil
}

func start(d ast.Decl) token.Pos {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Doc != nil {
			return d.Doc.Pos()
		}
	case *ast.GenDecl:
		if d.Doc != nil {
			return d.Doc.Pos()
		}
	}
	return d.Pos()
}

// index records every declaration of a library package and its new name.
func (b *bundler) index(p *packages.Package, libPrefix string) {
	prefix := strings.ReplaceAll(strings.TrimPrefix(p.PkgPath, libPrefix), "/", "_") + "_"
	add := func(id *ast.Ident, d *decl) {
		if obj := p.TypesInfo.Defs[id]; obj != nil && id.Name != "_" {
			b.decls[obj] = d
			b.rename[obj] = prefix + id.Name
		}
	}
	for _, f := range p.Syntax {
		for _, n := range f.Decls {
			// Positions are unique in the shared FileSet and give a stable order.
			d := &decl{pkg: p, node: n, order: int(n.Pos())}
			switch n := n.(type) {
			case *ast.FuncDecl:
				switch {
				case n.Recv != nil:
					fn := p.TypesInfo.Defs[n.Name].(*types.Func)
					recv := fn.Signature().Recv().Type()
					if ptr, ok := recv.(*types.Pointer); ok {
						recv = ptr.Elem()
					}
					obj := recv.(*types.Named).Obj()
					b.methods[obj] = append(b.methods[obj], d)
				case n.Name.Name == "init":
					b.inits[p.Types] = append(b.inits[p.Types], d)
				default:
					add(n.Name, d)
				}
			case *ast.GenDecl:
				if n.Tok == token.IMPORT {
					continue
				}
				for _, s := range n.Specs {
					one := d
					// Constants stay grouped because of iota and implicit repetition.
					if n.Tok != token.CONST && len(n.Specs) > 1 {
						one = &decl{pkg: p, order: int(s.Pos()),
							node: &ast.GenDecl{TokPos: s.Pos(), Tok: n.Tok, Specs: []ast.Spec{s}}}
					}
					switch s := s.(type) {
					case *ast.TypeSpec:
						add(s.Name, one)
					case *ast.ValueSpec:
						for _, id := range s.Names {
							add(id, one)
						}
					}
				}
			}
		}
	}
}

func (b *bundler) use(d *decl) {
	if b.used[d] {
		return
	}
	b.used[d] = true
	b.queue = append(b.queue, d)
	// A package that contributes anything also contributes its init functions.
	for _, i := range b.inits[d.pkg.Types] {
		b.use(i)
	}
}

// scan marks the library declarations referenced under node.
func (b *bundler) scan(info *types.Info, node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		for _, obj := range []types.Object{info.Uses[id], info.Defs[id]} {
			d, ok := b.decls[obj]
			if !ok {
				continue
			}
			b.use(d)
			for _, m := range b.methods[obj] {
				b.use(m)
			}
		}
		return true
	})
}

// newName returns the name an identifier must have after inlining.
func (b *bundler) newName(info *types.Info, id *ast.Ident) (string, bool) {
	obj := info.Uses[id]
	if obj == nil {
		obj = info.Defs[id]
	}
	// An embedded field is named after its type, so it follows the type's new name.
	if v, ok := obj.(*types.Var); ok && v.Embedded() {
		t := v.Type()
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		switch t := t.(type) {
		case *types.Named:
			obj = t.Origin().Obj()
		case *types.Alias:
			obj = t.Obj()
		}
	}
	name, ok := b.rename[obj]
	return name, ok
}

// apply turns pkg.Name into pkg_Name under node.
func (b *bundler) apply(info *types.Info, node ast.Node, libPrefix string) {
	astutil.Apply(node, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.SelectorExpr:
			x, ok := n.X.(*ast.Ident)
			if !ok {
				return true
			}
			pn, ok := info.Uses[x].(*types.PkgName)
			if !ok || !strings.HasPrefix(pn.Imported().Path(), libPrefix) {
				return true
			}
			if name, ok := b.newName(info, n.Sel); ok {
				c.Replace(&ast.Ident{NamePos: n.Pos(), Name: name})
				return false
			}
		case *ast.Ident:
			if name, ok := b.newName(info, n); ok {
				n.Name = name
			}
		}
		return true
	}, nil)
}
