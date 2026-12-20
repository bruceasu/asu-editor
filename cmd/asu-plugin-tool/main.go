package main

import (
	"log"
	"os"

	"asu-editor/internal/documents"
)

func main() {
	if err := documents.ServePluginWorker(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
