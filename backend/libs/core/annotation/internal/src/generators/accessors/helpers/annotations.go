package helpers

import (
	"fmt"
	"go/ast"
	"strings"
)

func Directive(group *ast.CommentGroup, name string) (string, bool, error) {
	if group == nil {
		return "", false, nil
	}
	value := ""
	for _, comment := range group.List {
		line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(comment.Text), "//"))
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "@"+name {
			continue
		}
		if len(fields) != 2 || value != "" {
			return "", false, fmt.Errorf("invalid or duplicate @%s directive", name)
		}
		value = fields[1]
	}
	return value, value != "", nil
}
