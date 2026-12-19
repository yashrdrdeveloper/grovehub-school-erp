package server

import "context"

type Server interface {
	Bind() error
	Run(context.Context) error
	Close() error
}
