// Developed for Anunzio International by Anzul Aqeel. Contact +971545822608 or +971585515742. Linkedin Profile: linkedin.com/in/anzulaqeel

package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Initialize Router
	r := NewRouter()

	fmt.Println("Server running on port 8000...")
	fmt.Println("Developed for Anunzio International")
	log.Fatal(http.ListenAndServe(":8000", r))
}

// Developed for Anunzio International by Anzul Aqeel. Contact +971545822608 or +971585515742. Linkedin Profile: linkedin.com/in/anzulaqeel
