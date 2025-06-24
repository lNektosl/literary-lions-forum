package endpoints

import (
	"log"
	"net/http"
)

func GetRoot(w http.ResponseWriter, r *http.Request) {
	log.Println("Received / request.")
}
