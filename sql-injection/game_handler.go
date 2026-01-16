func handleGetGames(w http.ResponseWriter, idStr string) {
    var games []models.Game
    var query string

    if idStr == "0" {
        query = "SELECT id_game, nama_game, developer, genre, harga, image_url FROM games"
    } else {
        query = "SELECT id_game, nama_game, developer, genre, harga, image_url FROM games WHERE id_game = " + idStr
    }
    
    rows, err := configs.DB.Query(query)
    if err != nil {
        http.Error(w, "SQL Error: "+err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    for rows.Next() {
        var game models.Game
        err := rows.Scan(&game.ID, &game.Nama, &game.Developer, &game.Genre, &game.Harga, &game.ImageURL)
        if err != nil {
            http.Error(w, "Gagal scan data", http.StatusInternalServerError)
            return
        }
        games = append(games, game)
    }
    utils.RespondJSON(w, games)
}