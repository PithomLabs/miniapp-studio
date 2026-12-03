package main

import "fixture.local/stubsdk"

func handle(transport any) {
	_ = stubsdk.NewClientWithTransport(transport)
}
