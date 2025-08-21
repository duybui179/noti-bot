package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

type FormData struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type Update struct {
	Message struct {
		Text string `json:"text"`
		From struct {
			ID int64 `json:"id"`
		} `json:"from"`
	} `json:"message"`
}

var db *sql.DB

func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./users.db")
	if err != nil {
		return err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY
	)`)
	return err
}

func saveUserID(userID int64) error {
	_, err := db.Exec("INSERT OR IGNORE INTO users(id) VALUES(?)", userID)
	return err
}

func getUserIDs() ([]string, error) {
	rows, err := db.Query("SELECT id FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var userIDs []string
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			continue
		}
		userIDs = append(userIDs, fmt.Sprintf("%d", id))
	}
	return userIDs, nil
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	var upd Update
	json.NewDecoder(r.Body).Decode(&upd)

	fmt.Println("Nhận được tin nhắn từ người dùng:", upd.Message.Text)
	fmt.Println("Nhận được tin nhắn từ người dùng:", upd.Message.From.ID)

	if upd.Message.Text == "/start" {
		userID := upd.Message.From.ID
		err := saveUserID(userID)
		if err != nil {
			http.Error(w, "Lưu user lỗi: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Đã lưu user!"))
		return
	}
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		phone := r.FormValue("phone")
		if name == "" || phone == "" {
			http.Error(w, "Missing name or phone", http.StatusBadRequest)
			return
		}
		botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
		chatID := os.Getenv("TELEGRAM_USER_ID")
		msg := fmt.Sprintf("Có submit mới:\nTên: %s\nSĐT: %s", name, phone)
		err := sendToTelegram(botToken, chatID, msg)
		if err != nil {
			http.Error(w, "Gửi Telegram lỗi: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("OK"))
	} else {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
			<form method="POST">
				<input name="name" placeholder="Tên"/><br>
				<input name="phone" placeholder="Số điện thoại"/><br>
				<button type="submit">Gửi</button>
			</form>
		`))
	}
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	userIDs, err := getUserIDs()
	if err != nil {
		http.Error(w, "Không đọc được file users.txt", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userIDs)
}

func notifyUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Chỉ hỗ trợ POST", http.StatusMethodNotAllowed)
		return
	}
	message := r.FormValue("message")
	if message == "" {
		http.Error(w, "Thiếu message", http.StatusBadRequest)
		return
	}
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	userIDs, err := getUserIDs()
	if err != nil {
		http.Error(w, "Không đọc được file users.txt", http.StatusInternalServerError)
		return
	}
	var sent, failed int
	for _, chatID := range userIDs {
		if chatID == "" {
			continue
		}
		err := sendToTelegram(botToken, chatID, message)
		if err != nil {
			failed++
			continue
		}
		sent++
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{
		"sent":   sent,
		"failed": failed,
	})
}
