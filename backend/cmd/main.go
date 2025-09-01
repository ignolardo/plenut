package main

import (
	"log"
	"plenut-backend/cmd/cmds"
)

func main() {
	if err := cmds.Execute(); err != nil {
		log.Fatal(err)
	}
}
