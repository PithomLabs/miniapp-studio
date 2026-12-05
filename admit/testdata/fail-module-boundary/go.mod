module fixture.local/fail-module-boundary

go 1.24

require (
	fixture.local/mod v0.0.0
	fixture.local/mod-evil v0.0.0
	fixture.local/mod/sub v0.0.0
)

replace fixture.local/mod => ./stubs/mod

replace fixture.local/mod/sub => ./stubs/modsub

replace fixture.local/mod-evil => ./stubs/modevil
