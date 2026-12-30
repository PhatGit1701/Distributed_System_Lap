# Hệ Thống Phân Tán — Tổng Hợp 12 Bài Lab (Go)

## Thông tin chung
| | |
| :--- | :--- |
| **Trường** | Khoa Công nghệ Thông tin 2, Học viện Công nghệ Bưu chính Viễn thông - Phân viện Thành phố Hồ Chí Minh |
| **Môn học phần** | INT1405 - Hệ thống Phân tán |
| **Giảng viên** | Lê Hà Thanh |
| **Mã sinh viên** | N23DCCN113 |
| **Họ và tên** | Trần Tấn Phát |
| **Email trường** | n23dccn113@student.ptithcm.edu.vn |
| **Email tạo repo** | tahpnatnart@gmail.com |

Mô tả bài tập, cách cài đặt, cách chạy và ảnh chụp màn hình của từng chương nằm trong `Lab_XX/README.md`.

Tất cả các bài lab được viết gọn bằng **Go**. Chỉ Lab 11 dùng thư viện ngoài (Gin, theo yêu cầu đề), các lab còn lại dùng thư viện chuẩn. Mỗi thư mục có `README.md` (cách chạy, đối chiếu rubric), `REPORT.md` (báo cáo thiết kế) và `output/` (trace mẫu, trừ Lab 01 là trang web). *(Slide Lecture 06 không có trang đề lab, Lab 06 làm theo bảng rubric.)*

- Nhánh **`main`**: Tổng hợp đầy đủ tất cả 12 thư mục `Lab_01` → `Lab_12`, kèm file [main.go](./main.go) và `go.work` ở thư mục gốc để chạy tổng hợp toàn bộ các bài lab (`go run .`) hoặc chạy lẻ một bài (`go run . Lab_04`).
- Từng nhánh **`Lab_XX`** (`Lab_01`, `Lab_02`, ..., `Lab_12`): Mỗi nhánh chứa độc lập đúng thư mục bài lab `Lab_XX` đó (Lab 07 và Lab 08 được tách thành 2 nhánh `Lab_07` và `Lab_08` riêng biệt).

## Danh Sách Bài Lab & Nhánh GitHub

| Bài Lab | Thư mục | Nhánh GitHub | Chủ đề chính |
| :--- | :--- | :--- | :--- |
| **Lab 01** | `Lab_01/` | `Lab_01` | Latency Hiding: Client-Side vs Server-Side Validation qua mạng WAN (`http://127.0.0.1:8080`) |
| **Lab 02** | `Lab_02/` | `Lab_02` | RPC Stub + Mini Chord DHT: Finger Table `O(log N)`, tra cứu iterative/recursive, nhắn tin theo tên |
| **Lab 03** | `Lab_03/` | `Lab_03` | Logical Clocks: Lamport Clock, Vector Clock & Phát hiện sự kiện đồng thời (`\|\|`) |
| **Lab 04** | `Lab_04/` | `Lab_04` | Leader Election: Thuật toán Bully trên 5 tiến trình TCP (`P5` sập → bầu `P4`) |
| **Lab 05** | `Lab_05/` | `Lab_05` | Two-Phase Commit (2PC): Coordinator + 3 Participant, ghi WAL bền vững & Crash Recovery |
| **Lab 06** | `Lab_06/` | `Lab_06` | Gifford Quorum: kiểm tra `N_R + N_W > N`, `N_W > N/2`, so sánh read-heavy/write-heavy, chịu lỗi |
| **Lab 07** | `Lab_07/` | `Lab_07` | Client-Centric Consistency: Session Proxy bảo đảm Read-Your-Writes & Monotonic Reads |
| **Lab 08** | `Lab_08/` | `Lab_08` | Epidemic Gossip (Push-Pull Anti-Entropy), Gifford Quorum (`N_R, N_W`) & Tombstone |
| **Lab 09** | `Lab_09/` | `Lab_09` | Secure RPC & KDC (Needham-Schroeder Ticket, AES-256-CBC, HMAC-SHA256, Nonce Anti-Replay) |
| **Lab 10** | `Lab_10/` | `Lab_10` | Secure Group Multicast: Cây khóa nhị phân LKH `O(log N)` Join/Leave + AES-256-GCM + ABAC |
| **Lab 11** | `Lab_11/` | `Lab_11` | RESTful Order Service (Gin): JWT HS256, HATEOAS `_links`, HTTP Status Semantics & OpenAPI 3.0 |
| **Lab 12** | `Lab_12/` | `Lab_12` | Distributed File System: NFS FileHandle, Close-to-Open `mtime` TTL Cache & HDFS 2x Replication |

---

## Cách Chạy Trên IntelliJ IDEA

1. **Cài plugin Go** (nếu chưa có): vào **File → Settings → Plugins → Marketplace**, tìm **Go** (JetBrains) → **Install** và khởi động lại IntelliJ.
2. **Cấu hình Go SDK (GOROOT)**: vào **File → Settings → Languages & Frameworks → Go → GOROOT**, chọn `D:\Go` (Go 1.26.5 đã cài sẵn trên máy).
3. **Cách 1 — Bấm nút ▶ trực tiếp trong file code**:
   - Mở file `main.go` của bất kỳ thư mục lab nào (ví dụ `Lab_04/main.go`).
   - Bấm biểu tượng **▶ màu xanh** cạnh `func main()` → chọn **Run 'go build main.go'**.
   - Muốn chạy test: mở `main_test.go` và bấm **▶** cạnh `func Test...`.
4. **Cách 2 — Chạy trong cửa sổ Terminal của IntelliJ (`Alt + F12`)**:
   ```powershell
   cd Lab_04
   go run .
   go test -v ./...
   ```
