package main

import "net/http"

func handle() {
	_, _ = http.Post("https://provider.local/charge", "text/plain", nil)
}
