GO — approved to start

I see **no structural blocker**. This is aligned with our clarified vision, appropriately scoped for v0.2.10, and gives us a concrete reusable framework capability rather than another agent platform.

I would make three refinements, but none should delay Phase 0 or require another approval round.

### **1. Clarify the voice architecture — important**

The two providers do not expose exactly the same architecture:

- **Deepgram Voice Agent API** bundles speech recognition, LLM integration and speech synthesis into one conversational WebSocket.&#x20;

  [image](https://www.google.com/s2/favicons?domain=https://developers.deepgram.com\&sz=32)

  Deepgram docs+1

- **ElevenLabs Speech Engine** handles speech recognition, synthesis, turn-taking and interruption, while the application server supplies the LLM logic.&#x20;

  [image](https://www.google.com/s2/favicons?domain=https://elevenlabs.io\&sz=32)

  ElevenLabs Documentation+1



For our design, the Go Agent Runtime must remain the owner of reasoning and tool execution.

Therefore:

- Use Deepgram's streaming STT/TTS capabilities as voice adapters, rather than letting its hosted agent loop replace ours.
- Use ElevenLabs Speech Engine with its server-side conversation callback invoking our Go Agent Runtime.
- Define a common voice contract for shared functionality, with optional interfaces for provider-specific capabilities such as real-time sessions and interruption.
- Run the same business-operation acceptance scenario through both providers.

Both vendors have official Go SDK support for the relevant voice APIs.&#x20;

[image](https://www.google.com/s2/favicons?domain=https://developers.deepgram.com\&sz=32)

Deepgram docs+1



### **2. Resolve the PostgreSQL question**

PG18 is already the established Miniapp Studio compatibility requirement. Do not reopen this decision or introduce a PG19 lane. Resolve the conflicting guideline according to the existing project governance.&#x20;

### **3. Clarify model-key provisioning**

Live gates should receive keys through owner-controlled, environment-only secret injection. Do not require Fly dashboard provisioning merely to run local live acceptance. Use Fly secrets only when an actual Fly-hosted test or deployment requires them.

### **Final direction**

Proceed with the proposed phases, branch, ownership table and `todo.md`.

The most important acceptance result is:

**One Go Agent Runtime, one Studio-authorized tool model, two interchangeable live voice providers, and a working voice-agent Miniapp—without making AI mandatory for ordinary Miniapps.**

No ORC changes. No second workflow runtime. No weakening of Studio guarantees.

**You have my GO for implementation toward Miniapp Studio v0.2.10.**