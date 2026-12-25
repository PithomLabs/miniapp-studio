# voice-lookup example

A runnable Miniapp-shaped voice loop over the `sdk` agent and voice
verbs: transcribe → bounded agent turn with a tool call → synthesize.

```sh
go run ./examples/voice-lookup
```

Runs key-free with no network: the three hooks are scripted in
`main.go`. In production the runtime executor binds these hooks to the
Eino engine and the live providers (see
`docs/voice-developer-guide.md`); Miniapp code stays identical, only the
hook bindings change.
