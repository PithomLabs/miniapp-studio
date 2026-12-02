package server

// Compile-only wiring proof: the production broker satisfies the
// intake token interface structurally (no import added to intake).
import (
	"testing"

	"github.com/PithomLabs/miniapp-studio/broker"
	"github.com/PithomLabs/miniapp-studio/intake"
)

var _ intake.BrokerMinter = (*broker.Broker)(nil)

func TestIntakeWiringCompiles(t *testing.T) {}
