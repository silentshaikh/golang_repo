package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"github.com/silentshaikh/rss_aggregator/internal/database"
	_ "github.com/lib/pq"
)
type apiConfig struct {
		DB *database.Queries
	}

func main() {
	

	// fmt.Println("Hello World")
	godotenv.Load()
	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Fatal("PORT not Found")
	}
	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("URL not Found")
	} 
	conn, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatal("Cant Connect to database : ", err)
	}
	// queries := database.New(newConnection)
	// if err != nil {
	// 	log.Fatal("Can't create to database connection : ", err)
	// }
	apiCfg := apiConfig{
		DB: database.New(conn),
	}
	
	

	chiRouter := chi.NewRouter()
	chiRouter.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerRead)
	v1Router.Get("/err", handlerErr)
	v1Router.Post("/users", apiCfg.handlerCreateUser)
	v1Router.Get("/users",apiCfg.middlewareAuth(apiCfg.handlerGetUser))
	v1Router.Post("/feeds", apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))
	v1Router.Get("/feeds", apiCfg.handlerGetFeed)
	// v1Router.Post("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))
	chiRouter.Mount("/v1", v1Router)
	theServer := &http.Server{
		Handler: chiRouter,
		Addr:    ":" + portStr,
	}
	log.Printf("Server starting on PORT %v", portStr)
	theErr := theServer.ListenAndServe()
	if theErr != nil {
		log.Fatal(theErr)
	}
	fmt.Println("Port :", portStr)
}
