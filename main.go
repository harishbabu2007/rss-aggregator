package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/harishbabu2007/rss-aggregator/internal/database"
	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	godotenv.Load(".env")

	portString := os.Getenv("PORT")
	if (portString == "") {
		log.Fatal("PORT not specified in .env")
	}

	dbURL := os.Getenv("DB_URL")
	if (dbURL == "") {
		log.Fatal("DB_URL not specified in .env")
	}


	// open sql connection
	conn, err_db := sql.Open("postgres", dbURL)
	if (err_db != nil) {
		log.Fatal("Can't connect to database:", err_db)
	}

	// db instance for all db ops
	apiCfg := apiConfig{ DB: database.New(conn) }

	// create new router
	router := chi.NewRouter()

	// cors handler
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"https://*", "http://*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: false,
		MaxAge: 300,
	}))


	// v1 router
	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerReadiness)
	v1Router.Get("/error", handlerErr)

	v1Router.Post("/users", apiCfg.handlerCreateUser)
	v1Router.Get("/users", apiCfg.middlewareAuth(apiCfg.handlerGetUser))

	v1Router.Post("/feeds", apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))
	v1Router.Get("/feeds", apiCfg.handlerGetFeeds)

	v1Router.Post("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))
	v1Router.Get("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerGetFeedFollows))
	v1Router.Delete("/feed_follows/{feedFollowID}", apiCfg.middlewareAuth(apiCfg.handlerDeleteFeedFollows))

	v1Router.Get("/posts", apiCfg.middlewareAuth(apiCfg.handlerGetPostsForUser))

	// mount sub routers to main router
	router.Mount("/v1", v1Router)


	// background scraping of rss feeds
	concurrecy, time_btw_reqs := getConcAndTimeBtwReqs()
	go startScraping(
		apiCfg.DB,
		concurrecy,
		time_btw_reqs,
	)

	// create new http server with chi router as handler
	srv := &http.Server{
		Handler: router,
		Addr: ":"+portString,
	}

	log.Printf("Server starting on port %v ...", portString)

	// listen for requests
	err := srv.ListenAndServe()
	
	if (err != nil) {
		log.Fatal(err)
	}
}

func getConcAndTimeBtwReqs() (int, time.Duration) {
	// concurrency
	concurrency_str := os.Getenv("CONCURRENCY")
	if (concurrency_str == ""){
		log.Fatal("CONCURRENCY not specified in .env")
	
	}
	concurrency, err := strconv.Atoi(concurrency_str)
	if (err != nil) {
		log.Fatal("CONCURRENCY is not proper in.env")
	}


	// time btw reqs
	time_btw_reqs_str := os.Getenv("TIME_BTW_REQS")
	if (time_btw_reqs_str == ""){
		log.Fatal("TIME_BTW_REQS not specified in .env")
	
	}
	time_btw_reqs, err := strconv.Atoi(time_btw_reqs_str)
	if (err != nil) {
		log.Fatal("TIME_BTW_REQS is not proper in.env")
	}	


	return concurrency, time.Duration(time_btw_reqs) * time.Second
}