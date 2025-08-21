package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"
	// Các handler đã được định nghĩa ở các file khác cùng package
)

func main() {
	godotenv.Load()
	if err := InitDB(); err != nil {
		panic("Không khởi tạo được DB: " + err.Error())
	}
	http.HandleFunc("/", formHandler)
	http.HandleFunc("/webhook", webhookHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/notify-users", notifyUsersHandler)
	fmt.Println("Server đang chạy tại http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}
