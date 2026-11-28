package reader

import "github.com/malakattallah2007/rq/internal/schema"

type Reader interface {
	Schema() []schema.Column
	Next() (schema.Row, error)
	Close() error
}
