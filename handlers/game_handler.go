package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"EC2-Injection-App/configs"
	"EC2-Injection-App/models"
	"EC2-Injection-App/utils"
)

// SQL Injection Vulnerable Handler
func HandleGames(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	var idStr string

	if len(path) > len("/api/games/") {
		idStr = path[len("/api/games/"):]
	} else {
		idStr = "0"
	}

	switch r.Method {
	case http.MethodGet:
		handleGetGames(w, idStr)
	case http.MethodPost:
		handlePostGame(w, r)
	case http.MethodPut, http.MethodDelete:
		id, _ := strconv.Atoi(idStr)
		if r.Method == http.MethodPut {
			handleUpdateGame(w, r, id)
		} else {
			handleDeleteGame(w, id)
		}
	}
}

// SQL Injection Vulnerable Handler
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

func handlePostGame(w http.ResponseWriter, r *http.Request) {
	var game models.Game
	if err := json.NewDecoder(r.Body).Decode(&game); err != nil {
		utils.RespondJSON(w, map[string]string{"error": "Data tidak valid"})
		return
	}

	_, err := configs.DB.Exec(
		"INSERT INTO games (nama_game, developer, genre, harga, image_url) VALUES (?, ?, ?, ?, ?)",
		game.Nama, game.Developer, game.Genre, game.Harga, game.ImageURL)

	if err != nil {
		utils.RespondJSON(w, map[string]string{"error": err.Error()})
		return
	}

	utils.RespondJSON(w, map[string]string{"message": "Game berhasil ditambahkan!"})
}

func handleUpdateGame(w http.ResponseWriter, r *http.Request, id int) {
	var game models.Game
	if err := json.NewDecoder(r.Body).Decode(&game); err != nil {
		http.Error(w, "Data tidak valid", http.StatusBadRequest)
		return
	}
	result, err := configs.DB.Exec("UPDATE games SET nama_game=?, developer=?, genre=?, harga=?, image_url=? WHERE id_game=?",
		game.Nama, game.Developer, game.Genre, game.Harga, game.ImageURL, id)
	if err != nil {
		http.Error(w, "Gagal memperbarui game", http.StatusInternalServerError)
		return
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Game dengan ID tersebut tidak ditemukan", http.StatusNotFound)
		return
	}
	utils.RespondJSON(w, map[string]string{"message": "Game berhasil diperbarui!"})
}

func handleDeleteGame(w http.ResponseWriter, id int) {
	result, err := configs.DB.Exec("DELETE FROM games WHERE id_game=?", id)
	if err != nil {
		http.Error(w, "Gagal menghapus game", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Game dengan ID tersebut tidak ditemukan", http.StatusNotFound)
		return
	}

	utils.RespondJSON(w, map[string]string{"message": "Game berhasil dihapus!"})
}