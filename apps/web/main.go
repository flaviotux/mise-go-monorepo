package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from web!")
	})

	fmt.Println("Starting web server on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
