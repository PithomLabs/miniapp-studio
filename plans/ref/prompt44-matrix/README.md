# Frozen reference: Prompt44 §5 provider-response matrix

Fabricated GitHub Actions API response samples (8 cases) preserved from the
Prompt44 increment as test vectors for the future agent-driven Investigator
build, per Prompt45 decision D3.

- **Not part of Studio's build.** No Go code in this repository reads this
  directory. Nothing here is imported, embedded, or executed by any test.
- **Frozen.** Do not extend. The future Investigator miniapp owns its own
  fixtures in its own workspace; these samples exist only as reference.
- **No real credentials.** The `creds-in-logs` case deliberately contains two
  vendor-documentation example keys (AWS and Stripe docs examples, inert by
  design) to exercise redaction. A secret-shape scan at relocation time found
  exactly those two planted values and nothing else.

Case notes (`note.txt` per case) describe what each sample is for.
