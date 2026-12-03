package eval

import (
	"fmt"

	"github.com/malakattallah2007/rq/internal/parser"
	"github.com/malakattallah2007/rq/internal/schema"
)

func Match(n parser.Node, cols []schema.Column, row schema.Row) (bool, error) {
	switch node := n.(type) {

	case parser.Compare:
		index := -1

		for i, col := range cols {
			if col.Name == node.Column {
				index = i
				break
			}
		}

		if index == -1 {
			return false, fmt.Errorf("column not found: %s", node.Column)
		}

		var value schema.Value
		if node.Quoted {
			value = schema.StringValue(node.Value)
		} else {
			value = schema.Infer(node.Value)
		}

		op, err := schema.ParseOp(node.Op)
		if err != nil {
			return false, err
		}

		ok, err := schema.Matches(row[index], op, value)
		if err != nil {
			return false, fmt.Errorf("column %q: %w", node.Column, err)
		}
		return ok, nil

	case parser.And:
		left, err := Match(node.L, cols, row)
		if err != nil {
			return false, err
		}

		right, err := Match(node.R, cols, row)
		if err != nil {
			return false, err
		}

		return left && right, nil

	case parser.Or:
		left, err := Match(node.L, cols, row)
		if err != nil {
			return false, err
		}

		right, err := Match(node.R, cols, row)
		if err != nil {
			return false, err
		}

		return left || right, nil

	case parser.Not:
		result, err := Match(node.X, cols, row)
		if err != nil {
			return false, err
		}

		return !result, nil
	}

	return false, fmt.Errorf("unknown node")
}

func Project(sel []string, cols []schema.Column, row schema.Row) schema.Row {
	var result schema.Row

	for _, name := range sel {
		for i, col := range cols {
			if col.Name == name {
				result = append(result, row[i])
				break
			}
		}
	}

	return result
}
