package main

import (
	"forum/frontend"
)

func main() {
	server := frontend.ForumServer{}

	server.Run()
}
