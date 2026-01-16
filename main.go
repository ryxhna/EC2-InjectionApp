package main

import (
	"fmt"
	"log"
	"net/http"
	"EC2-Injection-App/configs"
	"EC2-Injection-App/handlers"
	"EC2-Injection-App/middlewares"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
    PORT := 8081

    configs.ConnectDB()
    if configs.DB == nil {
        log.Fatal("Database connection failed")
    }
    defer configs.DB.Close()

    mux := http.NewServeMux()

    // API
    mux.HandleFunc("/api/games", handlers.HandleGames)
    mux.HandleFunc("/api/games/", handlers.HandleGames)

    // Frontend = folder catalog
    mux.Handle("/", http.FileServer(http.Dir("catalog")))

    loggedMux := middlewares.LogRequestHandler(mux)
    
    // DEVELOPMENT  ONLY
    // fmt.Printf("Server running at http://localhost:%d\n", PORT)
    fmt.Printf("Server berjalan di port %d (Container)\n", PORT)
    log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", PORT), loggedMux))
}
