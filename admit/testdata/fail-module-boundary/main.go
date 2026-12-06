package main

import (
	_ "fixture.local/mod"
	_ "fixture.local/mod-evil"
	_ "fixture.local/mod/sub"
)

func main() {}
