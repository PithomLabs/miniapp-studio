package main

import (
	"github.com/PithomLabs/miniapp-studio/t1/durable"
)

// remindDef declares the D+pgnative workflow: sequential durable steps
// with a signal wait (the durable import is the admission-visible
// marker; fixtures never compile).
var remindDef, _ = durable.Define("billing.invoice.remind", "v1", 5,
	durable.Step{Name: "send", Run: func(durable.StepCtx) (durable.StepOut, error) {
		return durable.StepOut{Result: []byte("sent")}, nil
	}},
	durable.Step{Name: "wait-ack", Run: func(durable.StepCtx) (durable.StepOut, error) {
		return durable.StepOut{Park: &durable.Park{SignalChannel: "ack"}}, nil
	}},
)
