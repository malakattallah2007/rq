package eval

import (
	"errors"

	"github.com/malakattallah2007/rq/internal/parser"
	"github.com/malakattallah2007/rq/internal/schema"
)

func Match(n parser.Node, cols []schema.Column, row schema.Row) (bool, error) {
	return false, errors.New("not implemented")
}

func Project(sel []string, cols []schema.Column, row schema.Row) schema.Row {
	return row
}
