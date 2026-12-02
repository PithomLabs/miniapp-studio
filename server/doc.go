// Package server is the Studio HTTP control plane: fail-closed
// configuration, machine-authenticated API routes, and handler wiring
// over runtime.Service. There are no pages, forms, sessions, or static
// assets; every route answers JSON. Handlers are thin: authenticate,
// invoke tools, encode. Nothing here dials Fly, holds provider
// credentials, or trusts caller-supplied identity.
package server
