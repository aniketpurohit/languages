package main // package declaration

// import statements
import (
	"fmt"
	"log"
	"net/http"
)

// handler function to respond to HTTP requests
func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}


// main function to start the server
func main() {
	http.HandleFunc("/", hello) // register the handler function for the root path
	log.Println("Server is starting on http://localhost:8080...") // log message to indicate server is starting
	// start the server and log any errors if it fails to start
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}