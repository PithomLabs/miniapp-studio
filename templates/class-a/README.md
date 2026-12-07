# Class A Miniapp template

Copy this directory into your registered workspace, then point
the `replace` line in `go.mod` at your Studio checkout:

```
replace github.com/PithomLabs/miniapp-studio/sdk => /path/to/miniapp-studio/sdk
```

Then `go build ./...` must pass. The declared contract in
`miniapp.json` matches the derived form — verify with:

```
studio contract check .
```

Any source edit that changes operations, permissions, keys,
uses, versions, or sites requires re-declaring (re-run with
`--emit-derived` and paste the result deliberately).
