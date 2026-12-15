# Hệ Thống Phân Tán — Tổng Hợp 11 Bài Lab (Go Standard Library)

Tất cả các bài lab được viết gọn bằng **Go (chỉ dùng thư viện chuẩn, 0 dependency ngoài)** để dễ đọc code và trình bày trực tiếp trên lớp. *(Lưu ý: Lecture 06 không có bài lab thực hành trong slide.)*

## Danh Sách Bài Lab & Nhánh Git

| Bài Lab | Thư mục | Nhánh Git | Chủ đề chính |
| :--- | :--- | :--- | :--- |
| **Lab 01** | `Lap01/` | `lab-01` | Latency Hiding: Client-Side vs Server-Side Validation qua mạng WAN (`http://127.0.0.1:8080`) |
| **Lab 02** | `Lap02/` | `lab-02` | Mini Chord DHT: Định danh SHA-1, Finger Table `O(log N)`, Service Registry qua TCP |
| **Lab 03** | `Lap_03/` | `Lab_03` | Logical Clocks: Lamport Clock, Vector Clock & Phát hiện sự kiện đồng thời (`\|\|`) |
| **Lab 04** | `Lap_04/` | `Lap_04` | Leader Election: Thuật toán Bully trên 5 tiến trình TCP (`P5` sập → bầu `P4`) |
| **Lab 05** | `Lap_05/` | `Lap_05` | Two-Phase Commit (2PC): Coordinator + 3 Participant, ghi WAL bền vững & Crash Recovery |
| **Lab 07** | `Lap_07/` | `lab-07` | Client-Centric Consistency: Session Proxy bảo đảm Read-Your-Writes & Monotonic Reads |
| **Lab 08** | `Lap_08/` | `lab-08` | Epidemic Gossip (Push-Pull Anti-Entropy), Gifford Quorum (`N_R, N_W`) & Tombstone |
| **Lab 09** | `Lap_09/` | `lab-09` | Secure RPC & KDC (Needham-Schroeder Ticket, AES-256-CBC, HMAC-SHA256, Nonce Anti-Replay) |
| **Lab 10** | `Lap_10/` | `lab-10` | Secure Group Multicast: Cây khóa nhị phân LKH `O(log N)` Join/Leave + AES-256-GCM + ABAC |
| **Lab 11** | `Lap_11/` | `lab-11` | RESTful Order Service: JWT HS256, HATEOAS `_links`, HTTP Status Semantics & OpenAPI 3.0 |
| **Lab 12** | `Lap_12/` | `lab-12` | Distributed File System: NFS FileHandle, Close-to-Open `mtime` TTL Cache & HDFS 2x Replication |

---

## Cách Chạy Trên IntelliJ IDEA

1. **Cài plugin Go** (nếu chưa có): vào **File → Settings → Plugins → Marketplace**, tìm **Go** (JetBrains) → **Install** và khởi động lại IntelliJ.
2. **Cấu hình Go SDK (GOROOT)**: vào **File → Settings → Languages & Frameworks → Go → GOROOT**, chọn `D:\Go` (Go 1.26.5 đã cài sẵn trên máy).
3. **Cách 1 — Bấm nút ▶ trực tiếp trong file code**:
   - Mở file `main.go` của bất kỳ thư mục lab nào (ví dụ `Lap_04/main.go`).
   - Bấm biểu tượng **▶ màu xanh** cạnh `func main()` → chọn **Run 'go build main.go'**. *(Mỗi bài được gói gọn trong 1 file `main.go` nên bấm ▶ chạy được ngay không cần chỉnh Run Configuration.)*
   - Muốn chạy test: mở `main_test.go` và bấm **▶** cạnh `func Test...`.
4. **Cách 2 — Chạy trong cửa sổ Terminal của IntelliJ (`Alt + F12`)**:
   ```powershell
   cd Lap_04
   go run .
   go test -v ./...
   ```
