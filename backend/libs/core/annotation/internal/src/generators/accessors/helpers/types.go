package helpers

import "go/ast"

type Method struct {
	Interface     string
	Name          string
	Receiver      string
	Dependency    string
	Target        string
	Signature     string
	Arguments     string
	HasResults    bool
	Variadic      bool
	Imports       []*ast.ImportSpec
	ImportAliases map[string]string
	AccessorAlias string
}
