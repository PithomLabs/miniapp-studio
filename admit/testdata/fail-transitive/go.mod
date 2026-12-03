module fixture.local/fail-transitive

go 1.24

require (
	fixture.local/evilstore v0.0.0
	fixture.local/helper v0.0.0
)

replace fixture.local/evilstore => ../shared-evil

replace fixture.local/helper => ../shared-helper
