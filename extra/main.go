package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}
	fmt.Printf("extra app on %s at %s\n", host, time.Now().UTC().Format(time.RFC3339))
}
