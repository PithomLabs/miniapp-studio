module fixture.local/fail-transport-resty

go 1.24

require github.com/go-resty/resty v0.0.0

replace github.com/go-resty/resty => ./stubs/resty
