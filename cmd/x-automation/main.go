package main

import (
	"context"
	"flag"
	"log"

	"github.com/xanygo/deskbot/internal/automation"
)

func main() {
	flag.Parse()
	input := flag.Arg(0)
	if input == "" {
		log.Fatalln("need js file input")
	}
	err := automation.RunJSFile(context.Background(), input)
	if err != nil {
		log.Fatalln("err=", err)
	}
}
