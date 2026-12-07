package demo

import (
	miniapp "github.com/PithomLabs/miniapp-studio/sdk"
	"time"
)

type In struct {
	ID   string
	Days int
}

type Out struct {
	ID string
}

var app = miniapp.New("demo")

var mailer = miniapp.CapabilityRef{ID: "demo.mailer"}

var approveSig = miniapp.Signal[string]{Name: "approve"}

var _ = miniapp.NewSignal[string]("approve", miniapp.Repeat(), miniapp.NoExpiry())

var _ = miniapp.NewSignal[string]("ping-signal", miniapp.Repeat(), miniapp.NoExpiry())

func label(id string) string {
	return "flow-" + id
}

func approveFlow(ctx miniapp.Run, in In) (Out, error) {
	name := label(in.ID)
	n, err := miniapp.LoadAs(ctx, "profile", func(r miniapp.LoadReader) (string, error) {
		rows, err := r.DB().Query(ctx.Context(), "SELECT x")
		if err != nil {
			return "", err
		}
		defer rows.Close()
		return "p", nil
	})
	if err != nil {
		return Out{}, err
	}
	_, err = miniapp.Effect(ctx, "send", mailer, n)
	if err != nil {
		return Out{}, err
	}
	sig, err := miniapp.Wait(ctx, "approval", approveSig)
	if err != nil {
		return Out{}, err
	}
	_ = sig
	if err := miniapp.Sleep(ctx, "settle", 24*time.Hour); err != nil {
		return Out{}, err
	}
	_ = name
	total, err := miniapp.TxAs(ctx, "commit", func(w miniapp.Writer) (int, error) {
		row := w.DB().QueryRow(ctx.Context(), "SELECT 1")
		var one int
		if err := row.Scan(&one); err != nil {
			return 0, err
		}
		if _, err := w.DB().Exec(ctx.Context(), "INSERT INTO t VALUES (1)"); err != nil {
			return 0, err
		}
		if _, err := miniapp.Start(w, "fanout", fanoutRef, in); err != nil {
			return 0, err
		}
		return one, nil
	})
	if err != nil {
		return Out{}, err
	}
	_ = total
	return Out{ID: in.ID}, nil
}

var _ = miniapp.Flow(app, "approve.flow", miniapp.Spec[In]{Permission: "approve.flow",
	LogicalKey: func(in In) string { return in.ID }, Version: 1},
	miniapp.WithSignals("approve"),
	approveFlow)

var _ = miniapp.Flow(app, "ping.flow", miniapp.Spec[In]{Permission: "ping.flow",
	LogicalKey: func(in In) string { return in.ID }, Version: 1},
	miniapp.WithSignals("ping-signal"),
	func(ctx miniapp.Run, in In) (string, error) {
		sig, err := miniapp.Wait(ctx, "ping", "ping-signal")
		if err != nil {
			return "", err
		}
		_ = sig
		return in.ID, nil
	})
