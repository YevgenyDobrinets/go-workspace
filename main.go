package main

import (
	"fmt"
	"log"

	"example.com/go-workspace/shared"
)

func main() {
	msg := shared.Greet("go-workspace")
	fmt.Println(msg)
	log.Printf("shared version: %s", shared.Version)
}
