package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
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

type Update struct {
	Message struct {
		Text string `json:"text"`
		From struct {
			ID int64 `json:"id"`
		} `json:"from"`
	} `json:"message"`
}

func saveUserID(userID int64) error {
	f, err := os.OpenFile("users.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(strconv.FormatInt(userID, 10) + "\n")
	return err
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	var upd Update
	json.NewDecoder(r.Body).Decode(&upd)

	fmt.Println("Nhận được tin nhắn từ người dùng:", upd.Message.Text)
	fmt.Println("Nhận được tin nhắn từ người dùng:", upd.Message.From.ID)

	if upd.Message.Text == "/start" {
		userID := upd.Message.From.ID
		err := saveUserID(userID) // Lưu user vào file users.txt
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

func usersHandler(w http.ResponseWriter, r *http.Request) {
	data, err := ioutil.ReadFile("users.txt")
	if err != nil {
		http.Error(w, "Không đọc được file users.txt", http.StatusInternalServerError)
		return
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var userIDs []string
	for _, line := range lines {
		if line != "" {
			userIDs = append(userIDs, line)
		}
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
	data, err := ioutil.ReadFile("test/users.txt")
	if err != nil {
		http.Error(w, "Không đọc được file users.txt", http.StatusInternalServerError)
		return
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var sent, failed int
	for _, chatID := range lines {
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

func main() {
	godotenv.Load()
	http.HandleFunc("/", formHandler)
	http.HandleFunc("/webhook", webhookHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/notify-users", notifyUsersHandler) // Thêm endpoint gửi tin nhắn cho list user
	fmt.Println("Server đang chạy tại http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}
