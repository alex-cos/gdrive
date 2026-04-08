package main

import "log"

func main() {
	if err := parseCLI(); err != nil {
		log.Fatal(err)
	}
}
