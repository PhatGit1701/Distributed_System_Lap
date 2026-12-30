# Lab 05: Thiết kế 2PC Simulator

## 1. Kiến trúc

```
                    +-----------------------+
                    |      COORDINATOR      |--- coordinator.wal
                    +--+--------+--------+--+
        VOTE_REQUEST   |        |        |   GLOBAL_COMMIT / GLOBAL_ABORT
                       v        v        v
                    +----+    +----+    +----+
                    | P1 |    | P2 |    | P3 |   mỗi node 1 TCP server
                    +-+--+    +-+--+    +-+--+
                      |         |         |
                   P1.wal    P2.wal    P3.wal
```

## 2. Máy trạng thái

```
Coordinator:  INIT --START_2PC--> WAIT --đủ 3 VOTE_COMMIT--> GLOBAL_COMMIT
                                    \--VOTE_ABORT / timeout--> GLOBAL_ABORT

Participant:  INIT --VOTE_COMMIT--> READY --GLOBAL_COMMIT--> COMMITTED
                \                     \----GLOBAL_ABORT---> ABORTED
                 \--VOTE_ABORT----------------------------> ABORTED
```

READY là trạng thái *uncertain*: đã hứa commit nên không được tự hủy, chưa có quyết định nên cũng không được tự commit.

## 3. Luật ghi log

Ghi và `fsync` trước, gửi message sau. Nếu không ghi được log thì chương trình dừng, vì đi tiếp sẽ phá tính bền vững.

| Sự cố | Bản ghi cuối trong WAL | Hành động khi khởi động lại |
| :--- | :--- | :--- |
| Participant sập trước khi bỏ phiếu | không có | không cần làm gì, Coordinator timeout rồi abort |
| Participant sập sau khi bỏ phiếu YES | VOTE_COMMIT | hỏi Coordinator bằng DECISION_REQ |
| Participant sập sau quyết định | GLOBAL_* | đã xong |
| Coordinator sập trước quyết định | START_2PC | ghi GLOBAL_ABORT, an toàn vì chưa ai được phép commit |
| Coordinator sập sau quyết định | GLOBAL_* | trả lời DECISION_REQ từ log |

## 4. Kết quả

| Tx | Sự cố | Quyết định | P2 cuối cùng |
| :--- | :--- | :--- | :--- |
| 101 | P3 lock conflict | GLOBAL_ABORT | ABORTED |
| 102 | không | GLOBAL_COMMIT | COMMITTED |
| 103 | P2 sập sau khi vote YES, chỉ nhận 2/3 ACK | GLOBAL_COMMIT | COMMITTED sau khi phục hồi từ WAL |

Test bổ sung: Coordinator sập khi P1 đang READY, P1 bị chặn cho tới khi Coordinator chạy lại.

## 5. Giới hạn

2PC là giao thức **blocking**: Coordinator chết thì Participant ở READY phải chờ và giữ khóa. 3PC hoặc Paxos Commit giải quyết việc này. Bài lab mô phỏng "commit" và "rollback" bằng chuyển trạng thái, không có dữ liệu thật phía sau.
