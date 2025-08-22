package main

import (
	"get-server-information/app"
	"log"
	"os"
)

func main() {
	aplication := app.ToGenerate()
	if erro := aplication.Run(os.Args); erro != nil {
		log.Fatal(erro)
	}

}
