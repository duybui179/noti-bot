
# NotiBot

Bạn cần đăng ký webhook với Telegram để Telegram biết gửi dữ liệu về endpoint /webhook của bạn.
Các bước thực hiện:

Đảm bảo server của bạn có thể truy cập từ Internet
Nếu chạy local, dùng ngrok để tạo một public URL trỏ về localhost:8080.

Gọi API Telegram để đăng ký webhook
Sử dụng lệnh sau (thay BOT_TOKEN và URL phù hợp):

Ví dụ:

Kiểm tra kết quả
Nếu thành công, Telegram sẽ trả về JSON với "ok": true.

Tóm tắt:

Tạo public URL cho server.
Gọi API setWebhook của Telegram với URL đó.
Sau khi đăng ký, Telegram sẽ gửi các sự kiện về endpoint /webhook của bạn.


```

curl -X POST "https://api.telegram.org/bot123456:ABC-DEF/setWebhook?url=https://abcd1234.ngrok.io/webhook"


curl -X POST "https://api.telegram.org/bot<BOT_TOKEN>/deleteWebhook"


curl -X POST "http://localhost:8080/notify-users" 


curl -X POST "http://localhost:8080/notify-users" \
  -H "Content-Type: application/json" \
  -d '{"user_id":123, "message":"Hello from noti-bot!"}'


  curl -X POST "http://localhost:8080/notify-users" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d 'message=Hello from noti-bot!'

curl -X POST "http://localhost:8080/notify-users" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "message=Hello from noti-bot!"

```