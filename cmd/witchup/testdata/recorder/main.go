// Test fixture records the working directory and argument vector only.
package main

import (
	"encoding/json"
	"os"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		os.Exit(1)
	}
	_ = json.NewEncoder(os.Stdout).Encode(append([]string{dir}, os.Args[1:]...))
}
