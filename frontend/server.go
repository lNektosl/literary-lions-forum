package frontend

import (
	"errors"
	"forum/frontend/endpoints"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ForumServer struct {
}

func (server *ForumServer) Run() {
	r := mux.NewRouter()

	r.HandleFunc("/", endpoints.GetRoot).Methods("GET")

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("frontend/static"))))

	portNumber := 22538

	log.Printf("server running at: http://localhost:%d/", portNumber)

	err := http.ListenAndServe(":"+strconv.Itoa(portNumber), r)

	if errors.Is(err, http.ErrServerClosed) {
		log.Println("server closed")
	} else if err != nil {
		log.Fatalf("error running server: %s\n", err.Error())
	}
}
