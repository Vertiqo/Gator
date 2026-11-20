package main

import (
	"fmt"
	"log"

	"github.com/vertiqo/gator/internal/config"
)

func main() {

	cfg, err := config.Read()

	if err != nil {
		log.Fatalf("couldnt load config: %v", err)
	}
	err = cfg.SetUser("ralf")

	if err != nil {
		log.Fatalf("couldnt update the username: %v", err)
	}

	cfg, err = config.Read()

	if err != nil {
		log.Fatalf("couldnt re-read the updated config: %v", err)
	}

	fmt.Printf("%+v\n", cfg)

}
