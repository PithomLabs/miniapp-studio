package main

import (
	"net/http"
	"time"
)

func Handle() { _, _ = http.Post("https://example.invalid", "", nil); _ = time.Now() }

func main() {}
