# Lab 01: Client-Server Split để che giấu độ trễ WAN

## 1. Kiến trúc

```
        CLIENT (trình duyệt)                                 SERVER (Go, cổng 8080)
+-----------------------------------+                +-----------------------------------+
| Form: username, email, password   |                | GET  /              -> index.html |
|            |                      |                |                                   |
|            v                      |                | POST /api/register                |
|  clientValidate()  [chỉ Task 2]   |                |   sleep(WAN) -> validate()        |
|     |            |                |   ~~ WAN ~~    |      |              |             |
|   sai: báo     đúng: gửi ---------|--------------->|     sai: 400       đúng: 200      |
|   lỗi ngay                        |<---------------|                                   |
|   0 RTT                           |     1 RTT      | validate() là nguồn quyết định    |
+-----------------------------------+                +-----------------------------------+
```

Task 1 bỏ qua `clientValidate()`, nên mọi lần nhập, kể cả nhập sai, đều đi hết đường tới Server.

## 2. Vì sao chuyển kiểm tra ra Client

Người dùng thường nhập sai vài lần trước khi đúng. Với k lần sai và độ trễ khứ hồi RTT:

| | Thời gian chờ | Số request |
| :--- | :--- | :--- |
| Traditional | (k + 1) x RTT | k + 1 |
| Latency Hiding | 1 x RTT | 1 |

Kiểm tra định dạng không cần dữ liệu ở Server, nên chạy ở Client là đủ. RTT không giảm được bằng phần cứng hay băng thông, chỉ có thể tránh phải trả nó.

## 3. Phân chia trách nhiệm và giao diện

| Kiểm tra | Client | Server | Lý do |
| :--- | :---: | :---: | :--- |
| Username >= 3 ký tự | có | có | chỉ là định dạng |
| Email có `@` và `.` | có | có | chỉ là định dạng |
| Password >= 6 ký tự | có | có | chỉ là định dạng |
| JSON hợp lệ, đúng method | không | có | Client không đáng tin |

Hai bên dùng cùng luật, nhưng vai trò khác nhau: Client để phản hồi nhanh, Server để quyết định. Test `TestServerIsAuthoritative` gửi thẳng request sai tới Server và xác nhận luôn nhận 400.

`POST /api/register`
- Request: `{"username": "...", "email": "...", "password": "..."}`
- 200: `{"success": true, "message": "...", "latencyMs": 1000}`
- 400: `{"success": false, "message": "lý do", "latencyMs": 1000}`
- 405: không phải POST

`GET|POST /api/latency`: đọc hoặc đặt độ trễ WAN giả lập.

## 4. Kết quả đo (Task 3)

Mỗi ô là trung bình 5 lần gửi email sai, đo bằng `performance.now()` trong Chromium. Độ trễ WAN được giả lập bằng `time.Sleep` ở Server.

| WAN giả lập | Traditional | Latency Hiding | Chênh lệch | HTTP request (Trad. / Hiding) |
| ---: | ---: | ---: | ---: | :---: |
| 100 ms | 104.2 ms | < 0.1 ms | 104.2 ms | 5 / 0 |
| 500 ms | 503.7 ms | < 0.1 ms | 503.7 ms | 5 / 0 |
| 1000 ms | 1003.4 ms | < 0.1 ms | 1003.4 ms | 5 / 0 |
| 2000 ms | 2003.6 ms | < 0.1 ms | 2003.6 ms | 5 / 0 |

Chi phí của Traditional tăng đúng theo RTT, còn Latency Hiding không phụ thuộc RTT. Với dữ liệu **hợp lệ**, cả hai chế độ đều tốn 1 RTT như nhau.

## 5. Liên hệ 8 giả định sai của Peter Deutsch

| Giả định sai | Kiểm tra ở Client có giúp không |
| :--- | :--- |
| Latency is zero | **Có, trực tiếp**: lỗi định dạng không còn phải chờ RTT |
| Bandwidth is infinite | **Có**: request sai không được gửi đi |
| Transport cost is zero | **Có**: bớt chi phí truyền và xử lý request vô ích |
| The network is reliable | **Một phần**: vẫn báo lỗi định dạng khi mất mạng, nhưng gửi thật thì vẫn cần mạng |
| The network is secure | **Không**: Client có thể bị sửa, nên Server phải kiểm tra lại |
| Topology doesn't change | Không liên quan |
| There is one administrator | Không liên quan |
| The network is homogeneous | Không liên quan |
