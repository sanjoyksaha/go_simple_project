package main

import (
	"fmt"
	"log"
	"net/http"
	"simple-project/internal/config"
	"simple-project/internal/database"
	"simple-project/internal/router"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	c, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(c.DSN())
	db, err := database.Connect(c.DSN())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to database")

	r := router.Setup(db)

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	fmt.Println(server)
	fmt.Println("Listening on http://localhost:8080")

	//log.Fatal(http.ListenAndServe(":8080", nil))
	log.Fatal(server.ListenAndServe())

}
