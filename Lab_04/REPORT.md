# Lab 04: Distributed Leader Election Simulator

Báo cáo thiết kế kiến trúc: thuật toán Bully trên 5 tiến trình TCP

## 1. Mục tiêu

Năm tiến trình P1..P5 cần luôn thống nhất một coordinator. Khi coordinator P5 bị dừng, các node còn lại phải tự phát hiện, bầu ra P4 và cùng công nhận P4, không cần ai can thiệp.

## 2. Kiến trúc

```
        PING / ELECTION / COORDINATOR (JSON qua TCP, 127.0.0.1)
   +------+     +------+     +------+     +------+     +------+
   |  P1  |<--->|  P2  |<--->|  P3  |<--->|  P4  |<--->|  P5  |
   +------+     +------+     +------+     +------+     +------+
                                                    leader ban đầu
   Mỗi node:  serve()          nhận và trả lời message
              heartbeatLoop()  định kỳ PING leader
              state            leaderID, alive, electing, round
```

Mỗi node mở một socket riêng và biết địa chỉ của mọi node khác (kết nối đầy đủ). Các node chạy trong cùng một chương trình Go dưới dạng goroutine, nhưng chỉ trao đổi qua socket, không đọc trạng thái của nhau.

| Message | Ý nghĩa | Trả lời |
| :--- | :--- | :--- |
| PING | hỏi leader còn sống không | ALIVE |
| ELECTION | node ID thấp hơn muốn bầu cử | OK, rồi tự tranh cử |
| COORDINATOR | người gửi là leader mới | OK |

## 3. Phát hiện lỗi

Mỗi node PING leader theo chu kỳ 300 ms. Sau 150 ms không có ALIVE, node coi leader đã sập và bắt đầu bầu cử. P2 được đặt lệch pha để PING trước, giúp trace giống slide. Thứ tự này không ảnh hưởng kết quả: node nào phát hiện trước thì P4 vẫn thắng.

| Tham số | Giá trị | Vai trò |
| :--- | :--- | :--- |
| Chu kỳ heartbeat | 300 ms | chậm nhất bao lâu thì có một lần PING |
| Timeout mỗi message | 150 ms | quá hạn thì coi node kia đã sập |
| Chờ COORDINATOR | 1500 ms | quá hạn thì bầu lại |

Theo các tham số này, từ lúc P5 sập tới lúc P4 thắng mất tối đa khoảng 600 ms: 300 ms chờ lượt PING, 150 ms timeout của PING và 150 ms P4 chờ P5 trả lời.

Timeout chỉ là phỏng đoán. Nếu P5 chỉ chậm chứ chưa chết, nó vẫn trả OK cho ELECTION rồi gửi lại COORDINATOR, nên hệ thống quay về P5.

## 4. Giao thức bầu cử

1. Node n gửi ELECTION tới mọi ID lớn hơn n.
2. Có ít nhất một OK: n nhường và chờ COORDINATOR.
3. Không có OK nào: n là ID cao nhất còn sống, tự nhận leader và gửi COORDINATOR xuống các ID thấp hơn.

Trạng thái của mỗi node:

```
             leader timeout / nhận ELECTION             không ai trả OK
  FOLLOWER ---------------------------------> ELECTING -----------------> LEADER
     ^                                        |      ^
     |  nhận COORDINATOR từ ID lớn hơn        |      | 1,5 giây không có
     +----------------------------------------+      | COORDINATOR: bầu lại
                                              +------+
```

| Tình huống đặc biệt | Cách xử lý |
| :--- | :--- |
| Nhiều node cùng bầu | cờ `electing` chặn mỗi node chạy hai cuộc bầu cùng lúc |
| Node lớn hơn trả OK rồi sập | sau 1,5 giây không có COORDINATOR thì bầu lại |
| ELECTION tới trễ, sau khi đã có leader | leader chỉ gửi lại COORDINATOR, không bầu lại |
| Bộ đếm giờ của cuộc bầu cũ | biến `round` làm nó tự vô hiệu |

## 5. Trace khi P5 sập

```
[SYSTEM] Active Leader P5 terminated.
[P2] Timeout detected! Leader P5 not responding. Initiating Election...
[P2] Send ELECTION -> P3, P4, P5
[P3] Recv ELECTION from P2 -> Reply OK
[P4] Recv ELECTION from P2 -> Reply OK
[P4] Send ELECTION -> P5
[P4] Timeout waiting for P5 -> NEW LEADER!
[P4] Broadcast COORDINATOR victory to P1, P2, P3
```

Đây là các dòng chính, trace đầy đủ nằm trong `output/trace.txt`. Vì các node chạy song song, thứ tự một vài dòng có thể khác nhau giữa các lần chạy.

## 6. Kiểm thử

| Kịch bản | Kết quả mong đợi |
| :--- | :--- |
| P5 sập | P1..P4 cùng nhận P4 |
| P5 vẫn sống, chờ vài chu kỳ heartbeat | leader không đổi |
| P5 sập, sau đó P4 sập | hội tụ về P3 |
| P5 và P4 sập cùng lúc | hội tụ về P3 |
| P4 sập giữa cuộc bầu cử | P2, P3 tự bầu lại, hội tụ về P3 |

Cả 5 kịch bản đều đạt, chạy lặp lại với race detector của Go không phát hiện tranh chấp dữ liệu.

## 7. Đánh giá

| Tiêu chí | Bully (đã chọn) | Ring Election |
| :--- | :--- | :--- |
| Message, tốt nhất | khoảng N, khi node cao thứ nhì phát hiện trước | khoảng 2N |
| Message, xấu nhất | O(N²), khi node thấp nhất phát hiện trước | O(N²) nếu mọi node cùng khởi động |
| Thời gian | vài timeout, các node tranh cử song song | đi tuần tự hết vòng, thường hai lượt |
| Node cần biết | địa chỉ của mọi node | các node kế tiếp trên vòng |

Với N = 5, số message của Bully không đáng kể, còn thời gian hội tụ ngắn hơn nên Bully được chọn. Khi N lớn, chi phí O(N²) và yêu cầu kết nối đầy đủ khiến Bully không còn phù hợp.

Giới hạn: Bully giả định mạng đồng bộ và không bị chia cắt. Nếu mạng tách đôi, mỗi nửa sẽ bầu một leader riêng (split-brain). Hệ thống thật tránh điều này bằng cách yêu cầu đa số phiếu, như Raft.
