package timestamp

import (
	"fmt"
	"net/http"
	"time"
	// replace with your actual module path
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
	fmt.Fprint(w, "Hello, world!")
}

func TimeStampHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
	currentTime := time.Now()
	fmt.Fprint(w, "Current timestamp:\n", currentTime.Format("15:04\n"))
}

func main() {
	http.HandleFunc("/hello", HelloHandler)
	http.HandleFunc("/timestamp", TimeStampHandler)
	http.ListenAndServe(":8080", nil)
}
