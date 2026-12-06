# V2P0-09 O1 presence-mechanism spike report v1

Question: which user-presence mechanism survives a scripted
agent with FULL local user privileges attacking its own
approval path? Candidates per plan2 §6: (a) WebAuthn
platform-authenticator flow from localhost, (b) OS-native
privilege prompt, (c) companion-device confirmation fallback.

## Empirical probes (`task vision:o1:spike`)

Evidence: `plans/evidence/vision/p0-o1-v2.log`
(v1 log holds a P1 harness bug, kept for audit).

- P1 pty-attack on the CURRENT ceremony: AUTOMATED. A
  same-user Python script drove the real `approve.Ceremony`
  through a pty, read the fingerprint, typed
  `approve <12hex>`, and got APPROVED with zero human
  involvement. The TTY+UID check is defeated by ~30 lines
  of scripting. O1 gap PROVEN, not merely inspected.
- P2 polkit availability: pkexec v124 present, but NO
  usable interactive auth agent in this session class
  (the one helper process observed was residue of the
  probe's own attempt). `timeout 8 pkexec true` → exit
  124 (hung, killed). An OS-native prompt is unanswerable
  headless: approvals would wedge rather than complete.
- P3 localhost-button: AUTOMATED. Plain HTTP POST to a
  toy 127.0.0.1 approver returned `{"approved":true}`.
  Localhost+button alone is rejected, empirically.

## Analysis (no live authenticator on this host)

- (b) OS-native prompt: resists pure scripting (the agent
  cannot type the owner's password into the polkit agent),
  but fails as PRIMARY for two reasons: headless
  unavailability (P2 — server/SSH sessions cannot approve
  at all), and auth-caching (`auth_*_keep` lets a recent
  owner authentication silently satisfy a later agent
  request). Defense-in-depth on interactive desktops only.
- (a) WebAuthn platform flow: the private key never leaves
  the platform authenticator / security key; each assertion
  needs a user gesture the agent cannot synthesize or
  extract. Challenge binds the exact approval digest +
  origin, defeating curl-replay and approval-URL theft.
  Only candidate surviving the stated red-team. Requires
  browser + authenticator; phishing/relay handled by
  origin+digest binding.
- (c) Companion device: trust moves fully off-host —
  strongest isolation, highest cost (second device,
  pairing, delivery infra). Correct FALLBACK where no
  platform authenticator exists.

## Verdict

PRIMARY: (a) WebAuthn platform-authenticator flow.
FALLBACK: (c) companion-device confirmation. REJECTED as
primary: current TTY+UID (P1-defeated), localhost+button
(P3-defeated), OS-native prompt as sole proof (headless
DoS + caching hole). Recorded as ADR-0016.

## Phase 1 live-proof requirements (not claimed here)

Real browser ceremony against localhost Studio; red-team
transcript showing agent curl-without-assertion refused;
assertion-to-digest binding test; fallback-path drill.
This spike claims the DECISION only.
