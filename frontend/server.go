package frontend

import (
	"errors"
	"forum/frontend/endpoints"
	"log"
	"net/http"
	"strconv"
)

type ForumServer struct {
}

func (server *ForumServer) Run() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", endpoints.GetRoot)

	portNumber := 22538

	log.Printf("Server is running at: http://localhost:%d/", portNumber)

	err := http.ListenAndServe(":"+strconv.Itoa(portNumber), mux)

	if errors.Is(err, http.ErrServerClosed) {
		log.Println("server closed.")
	} else if err != nil {
		log.Fatalf("error running server: %s\n", err.Error())
	}
}
