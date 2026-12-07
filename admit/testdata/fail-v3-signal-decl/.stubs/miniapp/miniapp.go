// Package miniapp is a fixture-only module-resolution stub mirroring
// the FROZEN v3 §3 registration shapes (Query/Command/Job/Batch/Flow,
// Spec, Unkeyed, sites, Approval). Fixtures import it so `go list`
// resolves offline; fixtures never compile and behavior never comes
// from here. Must stay import-free (stdlib only); replace targets
// stay inside each fixture.
package miniapp

type App struct{}
type CapabilityRef struct{}
type Aggregate struct{ Type, ID string }

func New(name string) *App { return &App{} }

type Spec[I any] struct {
	Permission string
	LogicalKey func(I) string
	KeyedBy    func(I) Aggregate
	Uses       []CapabilityRef
	Version    int
}

type Reader struct{}
type Writer struct{}
type Task struct{}
type Item struct{}
type Run struct{}

func Query[I, O any](app *App, name string, spec Spec[I], opts ...any) string   { return name }
func Command[I, O any](app *App, name string, spec Spec[I], opts ...any) string { return name }
func Job[I any](app *App, name string, spec Spec[I], opts ...any) string        { return name }
func Batch[I any](app *App, name string, spec Spec[I], opts ...any) string      { return name }
func Flow[I, O any](app *App, name string, spec Spec[I], opts ...any) string    { return name }
func Unkeyed() any                                                              { return nil }
func WithSignals(s ...any) any                                                  { return nil }
func Site(name string) string                                                   { return name }
func Effect(ctx any, site string, cap CapabilityRef, in any) (any, error)       { return nil, nil }
func Load(ctx any, site string, fn any) (any, error)                            { return nil, nil }
func Start(ctx any, ref string, in any) (any, error)                            { return nil, nil }

func Approval[I, D, V any](name string, opts ...any) string { return name }
func NewSignal[T any](name string, opts ...any) string      { return name }
func Once() any                                             { return nil }
func Repeat() any                                           { return nil }
func RequirePermission(p string) any                        { return nil }
func BindTo(fn any) any                                     { return nil }
func Authorize(fn any) any                                  { return nil }
func Expires(d any) any                                     { return nil }
func NoExpiry() any                                         { return nil }
