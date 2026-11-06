package main

import (
	"fmt"
	"os"
)

const appVersion = "0.6.1"

func main() {
	fmt.Printf("%s v%s (pid=%d)\n", "ZeroTrust_Proxy", appVersion, os.Getpid())
}
