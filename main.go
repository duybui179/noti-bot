package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type FormData struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// Gửi message tới Telegram
func sendToTelegram(botToken, chatID, message string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    message,
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		phone := r.FormValue("phone")
		if name == "" || phone == "" {
			http.Error(w, "Missing name or phone", http.StatusBadRequest)
			return
		}
		// Lấy thông tin bot và user từ biến môi trường hoặc hardcode
		botToken := os.Getenv("TELEGRAM_BOT_TOKEN") // hoặc điền trực tiếp "123456:ABC-DEF..."
		chatID := os.Getenv("TELEGRAM_USER_ID")     // hoặc điền trực tiếp ví dụ "123456789"
		msg := fmt.Sprintf("Có submit mới:\nTên: %s\nSĐT: %s", name, phone)
		err := sendToTelegram(botToken, chatID, msg)
		if err != nil {
			http.Error(w, "Gửi Telegram lỗi: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("OK"))
	} else {
		// Hiển thị form demo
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

func main() {
	http.HandleFunc("/", formHandler)
	fmt.Println("Server đang chạy tại http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}
