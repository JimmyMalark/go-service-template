package main

import (
	"log"

	"github.com/jimmymalark/go-service-template/internal/cli"
)

func main() {
	if err := cli.New().Root().Execute(); err != nil {
		log.Fatal(err)
	}
}
