# Lab 08: Thiết kế Gossip & Quorum KV Store

## 1. Kiến trúc

```
            Client proxy (NR, NW)
          PUT / GET qua TCP, đếm phản hồi
       /        /        |        \        \
    +----+   +----+   +----+   +----+   +----+
    | S1 |   | S2 |   | S3 |   | S4 |   | S5 |
    +----+   +----+   +----+   +----+   +----+
       ^________^________^________^________^
        mỗi 2 giây: Push-Pull với 1 peer ngẫu nhiên
```

## 2. Quorum

| Thao tác | Các bước |
| :--- | :--- |
| Đọc | hỏi tới khi đủ NR phản hồi, trả bản có version cao nhất |
| Ghi | đọc quorum lấy version mới nhất, ghi version + 1 tới khi đủ NW ACK |
| Xóa | giống ghi, với `is_tombstone = true` |

Node sập bị bỏ qua và client hỏi node kế tiếp. Không đủ quorum thì trả lỗi. Trace phần 1 cho đọc từ S5, S4, S3: S5 và S4 còn Ver 0 nhưng S3 thuộc cả hai quorum nên kết quả vẫn là 'Bob'.

## 3. Push-Pull

Bên gọi gửi toàn bộ state (push). Bên nhận gộp vào rồi trả lại state sau khi gộp (pull). Sau một phiên, hai node giống hệt nhau. Mỗi vòng, số node có dữ liệu mới tăng gần theo cấp số nhân, nên hội tụ sau khoảng O(log N) vòng.

Quy tắc gộp: version cao hơn thắng. Cùng version thì tombstone thắng, sau đó so giá trị. Quy ước này cần thiết khi hai client ghi đồng thời: nếu không có, hai node sẽ giữ hai giá trị khác nhau mãi mãi.

## 4. Tombstone

S4 còn 'Bob' Ver 1 khi S1..S3 đã xóa. Nếu xóa trắng bản ghi, lần gossip tiếp theo S4 sẽ đẩy 'Bob' trở lại. Với tombstone Ver 2, S4 thua khi so version và nhận luôn lệnh xóa.

## 5. Kiểm thử

- Ba cấu hình hợp lệ (3,3), (1,5), (2,4) đều đọc đúng bản mới nhất.
- NR=NW=3: sập 2 node vẫn đọc ghi được, sập 3 node thì báo lỗi.
- Xóa rồi gossip với node cũ: cả 5 node hội tụ về tombstone. Ghi lại key sau đó vẫn được (Ver 3).

## 6. Giới hạn

- Ghi thiếu ACK trả lỗi nhưng không hoàn tác ở các node đã nhận; gossip có thể lan bản ghi đó sau này.
- Tombstone chưa được dọn. Hệ thống thật giữ chúng đủ lâu để mọi node nhận được rồi mới xóa hẳn.
- Mỗi phiên gossip gửi toàn bộ state. Dữ liệu lớn cần Merkle tree để chỉ gửi phần khác nhau.
