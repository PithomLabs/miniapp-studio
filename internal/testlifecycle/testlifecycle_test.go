package testlifecycle

import (
	"errors"
	"os"
	"strconv"
	"syscall"
	"testing"
)

// fakeProber is the deterministic Prober: scripted Signal0
// outcomes plus fixed current start/boot facts.
type fakeProber struct {
	canVerify bool
	sigErr    map[int]error // pid -> Signal0 error (nil = alive)
	starts    map[int]string
	startErr  map[int]error
	boot      string
	bootErr   error
}

func (f *fakeProber) Signal0(pid int) error { return f.sigErr[pid] }
func (f *fakeProber) StartTicks(pid int) (string, error) {
	if err := f.startErr[pid]; err != nil {
		return "", err
	}
	return f.starts[pid], nil
}
func (f *fakeProber) BootID() (string, error) { return f.boot, f.bootErr }
func (f *fakeProber) CanVerify() bool         { return f.canVerify }

func liveFake() *fakeProber {
	return &fakeProber{
		canVerify: true,
		starts:    map[int]string{4242: "987654"},
		boot:      "boot-aaa",
	}
}

// TestClassifyMatrix pins the D2 rule: only positive death
// reaps; every doubt keeps.
func TestClassifyMatrix(t *testing.T) {
	errBoom := errors.New("boom")
	cases := []struct {
		name  string
		setup func(*fakeProber)
		pid   string
		start string
		boot  string
		want  Verdict
	}{
		{"live triple match", nil, "4242", "987654", "boot-aaa", OwnerLive},
		{"esrch dead", func(f *fakeProber) {
			f.sigErr = map[int]error{4242: syscall.ESRCH}
		}, "4242", "987654", "boot-aaa", OwnerDead},
		{"esrch dead without boot", func(f *fakeProber) {
			f.sigErr = map[int]error{4242: syscall.ESRCH}
		}, "4242", "987654", "", OwnerDead}, // absent pid needs no boot
		{"pid reuse start mismatch", nil, "4242", "111111", "boot-aaa", OwnerDead},
		{"reboot boot mismatch", nil, "4242", "987654", "boot-bbb", OwnerDead},
		{"vanished mid-check", func(f *fakeProber) {
			f.startErr = map[int]error{4242: errBoom}
		}, "4242", "987654", "boot-aaa", OwnerDead},
		{"eperm unknown", func(f *fakeProber) {
			f.sigErr = map[int]error{4242: syscall.EPERM}
		}, "4242", "987654", "boot-aaa", OwnerUnknown},
		{"signal error unknown", func(f *fakeProber) {
			f.sigErr = map[int]error{4242: errBoom}
		}, "4242", "987654", "boot-aaa", OwnerUnknown},
		{"unparseable pid unknown", nil, "not-a-pid", "987654", "boot-aaa", OwnerUnknown},
		{"empty pid unknown", nil, "", "987654", "boot-aaa", OwnerUnknown},
		{"zero pid unknown", nil, "0", "987654", "boot-aaa", OwnerUnknown},
		{"negative pid unknown", nil, "-7", "987654", "boot-aaa", OwnerUnknown},
		{"empty start unknown", nil, "4242", "", "boot-aaa", OwnerUnknown},
		{"unknown start unknown", nil, "4242", "unknown", "boot-aaa", OwnerUnknown},
		{"empty boot unknown", nil, "4242", "987654", "", OwnerUnknown},
		{"unknown boot unknown", nil, "4242", "987654", "unknown", OwnerUnknown},
		{"platform unverifiable", func(f *fakeProber) {
			f.canVerify = false
		}, "4242", "987654", "boot-aaa", OwnerUnknown},
		{"boot read fails unknown", func(f *fakeProber) {
			f.bootErr = errBoom
		}, "4242", "987654", "boot-aaa", OwnerUnknown},
		{"whitespace tolerated", nil, " 4242 ", " 987654 ", " boot-aaa ", OwnerLive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := liveFake()
			if tc.setup != nil {
				tc.setup(f)
			}
			if got := ClassifyOwner(f, tc.pid, tc.start, tc.boot); got != tc.want {
				t.Fatalf("ClassifyOwner(%q,%q,%q) = %v, want %v",
					tc.pid, tc.start, tc.boot, got, tc.want)
			}
		})
	}
}

// TestOwnerLabels pins the creation helper: fixed key order,
// full triple, explicit degrade, optional keep.
func TestOwnerLabels(t *testing.T) {
	f := liveFake()
	got := OwnerLabels(f, 4242, "devtest", true)
	wantKeys := []string{LabelManaged, LabelPID, LabelStart, LabelBoot, LabelLane, LabelKeep}
	if len(got) != len(wantKeys) {
		t.Fatalf("labels = %v (want %d)", got, len(wantKeys))
	}
	for i, k := range wantKeys {
		if got[i].Key != k {
			t.Fatalf("label[%d] = %q (want %q; order pinned)", i, got[i].Key, k)
		}
	}
	if got[1].Value != "4242" || got[2].Value != "987654" || got[3].Value != "boot-aaa" || got[4].Value != "devtest" {
		t.Fatalf("identity values = %+v", got)
	}
	plain := OwnerLabels(f, 4242, "x", false)
	if len(plain) != 5 {
		t.Fatalf("no-keep labels = %d (want 5)", len(plain))
	}
	broken := &fakeProber{canVerify: true,
		startErr: map[int]error{4242: errors.New("boom")}, bootErr: errors.New("boom")}
	dg := OwnerLabels(broken, 4242, "x", false)
	if dg[2].Value != "unknown" || dg[3].Value != "unknown" {
		t.Fatalf("degrade = %+v (want explicit unknown)", dg)
	}
}

// TestSystemProberSelfClassifiesLive proves the real prober
// positively verifies the test process itself (Linux gate;
// elsewhere CanVerify must be false, never a wrong verdict).
func TestSystemProberSelfClassifiesLive(t *testing.T) {
	var p SystemProber
	if !p.CanVerify() {
		t.Skip("platform cannot verify identity (fail-safe mode)")
	}
	self := currentIdentity(t, &p)
	if got := ClassifyOwner(&p, self.pid, self.start, self.boot); got != OwnerLive {
		t.Fatalf("self verdict = %v, want live", got)
	}
	// A recycled-pid simulation: same pid, wrong start => dead.
	if got := ClassifyOwner(&p, self.pid, self.start+"x", self.boot); got != OwnerDead {
		t.Fatalf("wrong-start verdict = %v, want dead", got)
	}
}

type identity struct{ pid, start, boot string }

func currentIdentity(t *testing.T, p *SystemProber) identity {
	t.Helper()
	me := os.Getpid()
	start, err := p.StartTicks(me)
	if err != nil {
		t.Fatalf("own starttime: %v", err)
	}
	boot, err := p.BootID()
	if err != nil {
		t.Fatalf("boot id: %v", err)
	}
	return identity{strconv.Itoa(me), start, boot}
}
