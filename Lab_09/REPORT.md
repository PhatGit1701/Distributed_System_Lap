# Lab 09: Security Report

## 1. Giao thức

```
Client_Alice (K_A)             KDC (K_A, K_B)            Server_Bob (K_B)
     | (1) Alice, Bob, R_A          |                          |
     |----------------------------->|                          |
     | (2) {R_A, Bob, K_AB, ticket}K_A                         |
     |<-----------------------------|                          |
     | (3) ticket = {Alice, K_AB, hạn dùng}K_B                 |
     |-------------------------------------------------------->|
     | (4) {R_B}K_AB                                           |
     |<--------------------------------------------------------|
     | (5) {R_B - 1}K_AB                                       |
     |-------------------------------------------------------->|
     | RPC: {method, key, val, nonce}K_AB + HMAC               |
     |<------------------------------------------------------->|
```

`{X}K` nghĩa là X mã hóa AES-256-CBC bằng K, kèm HMAC-SHA256. `R_A` chứng minh trả lời của KDC là mới. `R_B` chứng minh Alice thật sự có `K_AB` chứ không chỉ phát lại ticket cũ.

## 2. Mối đe dọa và biện pháp

| Tấn công | Biện pháp | Bằng chứng trong trace |
| :--- | :--- | :--- |
| Nghe lén | AES-256-CBC, IV ngẫu nhiên | dòng `[WIRE]` chỉ thấy bản mã |
| Sửa gói tin | HMAC trên IV và bản mã | `HMAC verification failed` |
| Phát lại RPC | nonce dùng một lần trong mỗi phiên | `REPLAY ATTACK REJECTED` |
| Gọi RPC khi chưa xác thực | chỉ phiên đã qua bước (5) mới được gọi | `not authenticated` |
| Ticket giả | ticket phải đúng HMAC với K_B | `invalid ticket` |
| Dùng request làm response | mỗi loại message có nhãn riêng trong HMAC | nhãn khác nhau thì HMAC không khớp |

## 3. Quyết định thiết kế

- **Encrypt-then-MAC**: kiểm tra HMAC trước khi giải mã, nên không để lộ lỗi padding cho kẻ tấn công (padding oracle).
- **Khóa MAC tách khỏi khóa AES**: suy ra từ `K_AB`, để không dùng một khóa cho hai mục đích.
- **Ticket có hạn 5 phút**: Needham-Schroeder gốc cho phép kẻ có `K_AB` cũ phát lại ticket cũ (tấn công Denning-Sacco). Thời hạn, giống Kerberos, thu hẹp lỗ hổng này.
- **`R_A`, `R_B` ngẫu nhiên**: các số 84920 và 10492 trong slide chỉ là ví dụ. Nếu cố định thì thử thách mất tác dụng.

## 4. Giới hạn

Khóa chủ được viết sẵn trong code cho tiện demo; hệ thống thật phải lưu trong kho bí mật. Các nonce đã dùng được giữ tới hết phiên nên bộ nhớ tăng theo số RPC. Hệ thống mới nên dùng AES-GCM (như Lab 10) thay cho CBC + HMAC. Không có forward secrecy: lộ `K_A` thì đọc được các phiên cũ đã ghi lại.
