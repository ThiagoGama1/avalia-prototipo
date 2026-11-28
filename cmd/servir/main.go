// Comando servir: servidor estático para ver o site localmente.
//
//	go run ./cmd/servir            # http://localhost:8080
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	pasta := flag.String("pasta", "docs", "pasta do site")
	porta := flag.String("porta", "8080", "porta HTTP")
	flag.Parse()

	log.Printf("servindo %s em http://localhost:%s", *pasta, *porta)
	log.Fatal(http.ListenAndServe("localhost:"+*porta, http.FileServer(http.Dir(*pasta))))
}
