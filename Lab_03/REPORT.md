# Lab 03: Thiết kế Logical Clock Simulator

## 1. Sơ đồ luồng

```
   +-------------+        +-------------+        +-------------+
   |  WORKER P0  |        |  WORKER P1  |        |  WORKER P2  |
   |  L, V[3]    |        |  L, V[3]    |        |  L, V[3]    |   thanh ghi riêng
   +--^-------+--+        +--^-------+--+        +--^-------+--+
      |       |              |       |              |       |
    Inbox0    |            Inbox1    |            Inbox2    |      hàng đợi vào
      ^       |              ^       |              ^       |
      +-------+----- Message{From, Lamport, Vector} --------+
              |                      |                      |
              +----------------------+----------------------+
                                     v
                              OUTPUT QUEUE (Event)
                                     v
                                 sink(): in log, báo conflict
```

Không có biến đồng hồ dùng chung. `sink` là goroutine duy nhất đọc output queue, nên log cũng không cần khóa.

## 2. Vòng lặp sự kiện

Mỗi worker lặp: chọn ngẫu nhiên LOCAL, SEND hoặc RECEIVE. Nếu chọn RECEIVE mà hàng đợi trống thì làm LOCAL, để worker không bị treo. Khi hết lượt, các worker chờ nhau ngừng gửi rồi nhận nốt message còn lại, nên số SEND luôn bằng số RECV. Inbox đủ chỗ cho mọi message có thể có nên SEND không bao giờ chặn, tránh deadlock vòng tròn.

## 3. Phát hiện conflict

| Tình huống | So sánh |
| :--- | :--- |
| Khi nhận message (phần B) | vector của message với vector cục bộ trước khi merge |
| Trace mẫu trong slide (phần A) | sự kiện của P2 với sự kiện mới nhất của tiến trình khác, vì P2 không nhận message nào |

Phải so **trước** khi merge: sau khi merge thì vector cục bộ luôn >= vector của message, không bao giờ thấy conflict.

Ở phần A chương trình báo thêm `P2 || P0`, slide chỉ in `P2 || P1`. Cả hai đều đúng: [0,0,1] không so sánh được với [2,0,0].

## 4. Vì sao cần Vector Clock

Lamport bảo đảm `a → b` thì `L(a) < L(b)`, nhưng chiều ngược lại không đúng: trong trace mẫu, P2 có L=1 nhỏ hơn P1 có L=3 dù hai sự kiện độc lập. Vector clock phân biệt được, đổi lại mỗi message phải mang N số nguyên.
