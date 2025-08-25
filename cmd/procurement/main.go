package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Define a basic handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Procurement System is running!")

	})
	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
