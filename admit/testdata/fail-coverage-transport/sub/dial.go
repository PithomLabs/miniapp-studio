package sub

import "net/http"

func Dial() { _, _ = http.Get("https://example.invalid") }
