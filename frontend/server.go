package frontend

import (
	"errors"
	"forum/backend/middleware"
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

	r.HandleFunc("/", endpoints.GetRootPage).Methods("GET")
	r.HandleFunc("/profile", endpoints.GetProfilePage).Methods("GET")
	r.HandleFunc("/profile/{username:[a-zA-Z0-9_]+}", endpoints.GetProfilePage).Methods("GET")
	r.HandleFunc("/post/{id:[0-9]+}", endpoints.GetPostPage).Methods("GET")
	r.HandleFunc("/post/{id:[0-9]+}/like", endpoints.UpdatePostLike).Methods("POST")
	r.HandleFunc("/post/{id:[0-9]+}", endpoints.AddComment).Methods("POST")
	r.HandleFunc("/post_form", endpoints.GetPostFormPage).Methods("GET")
	r.HandleFunc("/post_form", endpoints.HandlePostForm).Methods("POST")
	r.HandleFunc("/login", endpoints.GetLoginPage).Methods("GET")
	r.HandleFunc("/login", endpoints.LogIn).Methods("POST")
	r.HandleFunc("/registration", endpoints.GetRegistrationPage).Methods("GET")
	r.HandleFunc("/registration", endpoints.CreateUser).Methods("POST")
	r.HandleFunc("/category/{id:[0-9]+}", endpoints.GetCategoryPage).Methods("GET")
	r.HandleFunc("/logout", endpoints.LogOut)

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("frontend/static"))))

	portNumber := 22538

	log.Printf("server running at: http://localhost:%d/", portNumber)

	err := http.ListenAndServe(":"+strconv.Itoa(portNumber), middleware.RecoveryMiddleware(r))

	if errors.Is(err, http.ErrServerClosed) {
		log.Println("server closed")
	} else if err != nil {
		log.Fatalf("error running server: %s\n", err.Error())
	}
}
