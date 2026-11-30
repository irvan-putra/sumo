// Package backend defines where sumo deploys to. Today there is one backend,
// a Sumopod VPS reached over SSH. The interface keeps room for others (for
// example Sumopod Apps, if an API turns out to exist).
package backend

import "context"

type InitOptions struct {
	Domain string
}

type UpOptions struct {
	Name string
	Port int
	Dir  string
	Env  []string // KEY=VALUE
}

type UpResult struct {
	URL string
}

type Backend interface {
	Init(ctx context.Context, o InitOptions) error
	Up(ctx context.Context, o UpOptions) (UpResult, error)
	Logs(ctx context.Context, name string, follow bool) error
	List(ctx context.Context) error
	Remove(ctx context.Context, name string) error
}
