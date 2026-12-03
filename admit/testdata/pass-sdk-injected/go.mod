module fixture.local/pass-sdk-injected

go 1.24

require fixture.local/stubsdk v0.0.0

replace fixture.local/stubsdk => ./stubsdk
