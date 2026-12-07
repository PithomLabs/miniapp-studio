// Command demo: Class A Miniapp template (plan2 V2P2-06).
// One Query (unkeyed read) + one Command (keyed write stub).
// Business logic lives here, in the Miniapp — never in Studio.
package main

import (
	miniapp "github.com/PithomLabs/miniapp-studio/sdk"
)

type GetInput struct{ ID string }
type CreateInput struct{ ID string }

var app = miniapp.New("demo")

var _ = miniapp.Query[GetInput, string](app, "greeting.get",
	miniapp.Spec[GetInput]{Permission: "greeting.read"},
	miniapp.Unkeyed(),
	func(ctx miniapp.Reader, q GetInput) (string, error) {
		return "hello " + q.ID, nil
	},
)

var _ = miniapp.Command[CreateInput, string](app, "greeting.create",
	miniapp.Spec[CreateInput]{
		Permission: "greeting.create",
		LogicalKey: func(in CreateInput) string { return "greeting:" + in.ID },
	},
	func(ctx miniapp.Writer, in CreateInput) (string, error) {
		return in.ID, nil
	},
)

func main() {
	ops := app.Operations()
	println("registered", len(ops), "operations")
}
