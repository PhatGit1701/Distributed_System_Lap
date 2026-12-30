# Lab 02: Tóm tắt kiểm chứng

Bảng rubric cho chọn RPC stub **hoặc** DNS zone. Bài này chọn RPC stub, đồng thời làm đủ phần Lab Briefing trong slide: mini-DHT registry, giao tiếp bằng socket, finger table `O(log N)`, và client nhắn tin được cho node dù node đổi địa chỉ IP.

## 1. Đường đi của một lời gọi RPC

```
client             client stub              mạng TCP            server stub           thủ tục
  | Get("chat-bob")    |                                             |                   |
  |------------------->| marshal: [độ dài][JSON]                     |                   |
  |                    |-------------------------------------------->| unmarshal         |
  |                    |                                             |------------------>|
  |                    |                                             |<------------------|
  |                    |<--------------------------------------------| marshal kết quả   |
  |<-------------------| unmarshal                                   |                   |
```

Phía gọi chỉ thấy một hàm bình thường. Cần khung có độ dài vì TCP là luồng byte, không giữ ranh giới giữa các thông điệp.

## 2. Hai kiểu phân giải tên

| | Iterative | Recursive |
| :--- | :--- | :--- |
| Ai đi hỏi node kế tiếp | client | chính các node |
| Client gửi | một request mỗi hop | một request |
| Tải lên node | thấp | cao hơn, phải giữ kết nối chờ node sau |

Với `chat-bob` (keyID 163) từ Node-G(110), cả hai cho cùng đường đi: Node-G(110) → Node-D(160) → Node-C(170). Finger table cho phép nhảy thẳng 110 → 160, bỏ qua ba node ở giữa.

## 3. Kết quả kiểm chứng

| Điều cần kiểm chứng | Cách làm | Kết quả |
| :--- | :--- | :--- |
| Phân giải đúng | 8 node x 7 khóa, cả hai kiểu, so với successor tính trực tiếp | đúng hết, không quá 8 hop |
| Đổi địa chỉ | đích chuyển từ 127.0.0.1 sang 127.0.0.2 rồi đăng ký lại | message tới nơi, code client không đổi |
| Chịu lỗi | tắt node chủ của khóa | mọi node còn lại vẫn tra được từ bản sao |

## 4. Giới hạn

Tập node cố định khi khởi động: chưa có giao thức join/stabilize của Chord, và khi một node sập, số bản sao không được bù lại. Không gian ID chỉ 8 bit để dễ theo dõi, nên có thể trùng ID nếu thêm nhiều node (chương trình báo lỗi trong trường hợp đó).
