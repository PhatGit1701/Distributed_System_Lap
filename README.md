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

## Giới thiệu repo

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

## Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b main https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab 11 dùng thư viện Gin, nên lần chạy đầu cần có mạng để Go tự tải về. Các lab khác không cần cài thêm gói nào.

Chạy lần lượt tất cả các lab từ thư mục gốc: `go run .`. Chạy một lab: `go run . Lab_04`, hoặc vào thư mục lab như hướng dẫn ở từng chương bên dưới.

---

## Mô tả bài tập, cách chạy và ảnh chụp màn hình theo từng chương

### Lab 01: Client-Server Form-Validation Split Layout / Architecting Latency Hiding
**Mô tả bài tập**

- **Thuộc**: Chương 1 (Lecture 01) - Overview
- **Tên bài**: Client-Server Form-Validation Split Layout / Architecting Latency Hiding
- **Nhiệm vụ**: Thiết kế và cài đặt kiến trúc client-server, chuyển phần kiểm tra dữ liệu nhập sang client để che giấu độ trễ mạng WAN.
- **Yêu cầu**:
  - Task 1: xây dựng form đăng ký kiểm tra ở phía server, quan sát độ trễ khứ hồi khi gửi dữ liệu sai.
  - Task 2: đưa mã JavaScript xuống client để kiểm tra định dạng dữ liệu trước khi gửi.
  - Task 3: đo và so sánh chênh lệch hiệu năng, ghi lại kiểm tra cục bộ giảm nhẹ được giả định sai nào trong 8 giả định của Peter Deutsch.
- **Sản phẩm cần nộp**: Sơ đồ kiến trúc, lập luận che giấu độ trễ, phân chia giao diện client/server.

**Cách chạy**
```powershell
cd Lab_01
go run .   # sau đó mở http://127.0.0.1:8080
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 01](./Lab_01/images/run.png)

Chi tiết: [README](./Lab_01/README.md) · [Báo cáo thiết kế](./Lab_01/REPORT.md)

### Lab 02: Communication & Naming Lab (RPC / DNS)
**Mô tả bài tập**

- **Thuộc**: Chương 2 (Lecture 02) - Distributed Communication and Naming
- **Tên bài**: Communication & Naming Lab (RPC / DNS)
- **Nhiệm vụ**: Cấu hình RPC client-server stub cơ bản, hoặc kiểm tra phân giải DNS phân cấp. Theo slide: cài đặt mini-DHT registry và messaging client.
- **Yêu cầu**:
  - Dùng socket để các node giao tiếp với nhau.
  - Xây dựng finger table `O(log N)` để phân giải tên phẳng.
  - Hệ thống chịu lỗi: client vẫn tìm và nhắn tin được cho node dù node đổi địa chỉ IP.
- **Sản phẩm cần nộp**: RPC stub hoặc cấu hình DNS zone, trace truy vấn, tóm tắt kiểm chứng ngắn.

**Cách chạy**
```powershell
cd Lab_02
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 02](./Lab_02/images/run.png)

Chi tiết: [README](./Lab_02/README.md) · [Báo cáo thiết kế](./Lab_02/REPORT.md)

### Lab 03: Logical Clock Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 3 (Lecture 03) - Time and Synchronization
- **Tên bài**: Logical Clock Simulator
- **Nhiệm vụ**: Cài đặt 3 tiến trình dạng luồng chạy đồng thời (P0, P1, P2), giao tiếp qua hàng đợi thread-safe, có đồng hồ Lamport và Vector.
- **Yêu cầu**:
  - Lamport clock là một số nguyên, Vector clock là mảng 3 số nguyên.
  - Mỗi luồng sinh ngẫu nhiên sự kiện cục bộ, gửi message (kèm vector timestamp), nhận message (merge bằng max từng phần tử).
  - Tự động ghi log khi vector nhận được xung đột đồng thời với vector cục bộ.
  - Đồng bộ bằng hàng đợi message, không dùng biến toàn cục chia sẻ.
- **Sản phẩm cần nộp**: Mã nguồn chạy được, log sự kiện cho thấy cập nhật Lamport/Vector và các xung đột.

**Cách chạy**
```powershell
cd Lab_03
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 03](./Lab_03/images/run.png)

Chi tiết: [README](./Lab_03/README.md) · [Báo cáo thiết kế](./Lab_03/REPORT.md)

### Lab 04: Distributed Leader Election Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 4 (Lecture 04) - Processes and Coordination
- **Tên bài**: Distributed Leader Election Simulator
- **Nhiệm vụ**: Cài đặt 5 tiến trình socket (P1..P5) bầu coordinator, có giả lập coordinator bị sập.
- **Yêu cầu**:
  - Cài đặt thuật toán Bully hoặc Ring Election.
  - Giả lập sự cố bằng cách dừng leader P5.
  - Các node còn lại phát hiện timeout và bầu leader mới P4.
- **Sản phẩm cần nộp**: Mã nguồn chạy được, log trace bầu cử, báo cáo thiết kế kiến trúc 2 trang.

**Cách chạy**
```powershell
cd Lab_04
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 04](./Lab_04/images/run.png)

Chi tiết: [README](./Lab_04/README.md) · [Báo cáo thiết kế](./Lab_04/REPORT.md)

### Lab 05: Two-Phase Commit (2PC) Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 5 (Lecture 05) - Transactions and Fault Tolerance
- **Tên bài**: Two-Phase Commit (2PC) Simulator
- **Nhiệm vụ**: Cài đặt 1 Coordinator và 3 Participant dạng socket server, có Write-Ahead Logging đồng bộ và phục hồi khi abort/khởi động lại.
- **Yêu cầu**:
  - Đủ các chuyển trạng thái VOTE_REQUEST, GLOBAL_COMMIT, GLOBAL_ABORT.
  - Ghi đồng bộ thay đổi trạng thái xuống file WAL cục bộ trước khi gửi message.
  - Giả lập Participant bỏ phiếu ABORT và phục hồi từ log sau khi khởi động lại.
- **Sản phẩm cần nộp**: Mã nguồn coordinator và participant, file WAL, trace giả lập sự cố, báo cáo thiết kế.

**Cách chạy**
```powershell
cd Lab_05
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 05](./Lab_05/images/run.png)

Chi tiết: [README](./Lab_05/README.md) · [Báo cáo thiết kế](./Lab_05/REPORT.md)

### Lab 06: Quorum-Based Key-Value Store (Voting Rules)
**Mô tả bài tập**

- **Thuộc**: Chương 6 (Lecture 06) - Consistency and Replication
- **Tên bài**: Quorum-Based Key-Value Store (Voting Rules)
- **Nhiệm vụ**: Cài đặt và kiểm chứng hai bất đẳng thức quorum của Gifford (`NR + NW > N` và `NW > N/2`) trên nhiều cấu hình đọc/ghi mô phỏng.
- **Yêu cầu**:
  - Kiểm tra đúng hai luật giao nhau của quorum.
  - Thử các kịch bản đọc nhiều, ghi nhiều và chịu lỗi khi replica sập.
  - Có tài liệu và trace console rõ ràng.
- **Sản phẩm cần nộp**: Chương trình kiểm tra quorum, các test case đọc nhiều và cân bằng, trace console.

**Cách chạy**
```powershell
cd Lab_06
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 06](./Lab_06/images/run.png)

Chi tiết: [README](./Lab_06/README.md) · [Báo cáo thiết kế](./Lab_06/REPORT.md)

### Lab 07: Client-Centric Session Proxy Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 7 (Lecture 07) - Consistency Models
- **Tên bài**: Client-Centric Session Proxy Simulator
- **Nhiệm vụ**: Cài đặt proxy đứng giữa ứng dụng client và 3 kho dữ liệu nhân bản (S1, S2, S3), theo dõi các session vector V_read và V_write.
- **Yêu cầu**:
  - Proxy theo dõi session vector của client.
  - Bảo đảm Monotonic Reads và Read-Your-Writes.
  - Mô phỏng độ trễ mạng và sự lệch nhau giữa các replica.
  - Khi client được chuyển tới replica cũ, proxy phải chờ hoặc lấy write set còn thiếu.
- **Sản phẩm cần nộp**: Mã nguồn proxy và replica, trace phục hồi replica cũ, báo cáo thiết kế.

**Cách chạy**
```powershell
cd Lab_07
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 07](./Lab_07/images/run.png)

Chi tiết: [README](./Lab_07/README.md) · [Báo cáo thiết kế](./Lab_07/REPORT.md)

### Lab 08: Distributed Gossip & Quorum KV Store Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 8 (Lecture 08) - Consistency Protocols and Quorum Systems
- **Tên bài**: Distributed Gossip & Quorum KV Store Simulator
- **Nhiệm vụ**: Cài đặt 5 replica server (S1..S5) qua TCP/UDP socket, kết hợp Gifford Quorum, gossip và tombstone.
- **Yêu cầu**:
  - Quorum voting với NR, NW cấu hình được, trả về bản có version cao nhất.
  - Push-Pull Anti-Entropy: mỗi 2 giây mỗi replica chọn ngẫu nhiên một peer để đồng bộ.
  - Dùng Death Certificate (tombstone) cho dữ liệu đã xóa.
  - Cấu trúc bộ nhớ: key -> {value, version_number, is_tombstone}.
- **Sản phẩm cần nộp**: Mã nguồn replica và proxy, log hội tụ anti-entropy và tombstone, báo cáo thiết kế.

**Cách chạy**
```powershell
cd Lab_08
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 08](./Lab_08/images/run.png)

Chi tiết: [README](./Lab_08/README.md) · [Báo cáo thiết kế](./Lab_08/REPORT.md)

### Lab 09: Secure RPC & KDC Authentication Proxy Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 9 (Lecture 09) - Security Concepts
- **Tên bài**: Secure RPC & KDC Authentication Proxy Simulator
- **Nhiệm vụ**: Cài đặt 3 tiến trình socket: KDC Daemon, Client và Secure Resource Server.
- **Yêu cầu**:
  - Chuỗi cấp ticket Needham-Schroeder.
  - Mã hóa payload RPC bằng AES-CBC với khóa phiên K_AB.
  - Đính kèm HMAC-SHA256 vào mọi message RPC.
  - Kiểm tra nonce để phát hiện và từ chối gói RPC bị phát lại.
- **Sản phẩm cần nộp**: Mã nguồn 3 tiến trình, log RPC đã mã hóa và xác thực, báo cáo bảo mật.

**Cách chạy**
```powershell
cd Lab_09
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 09](./Lab_09/images/run.png)

Chi tiết: [README](./Lab_09/README.md) · [Báo cáo thiết kế](./Lab_09/REPORT.md)

### Lab 10: Secure Group Multicast & ABAC Policy Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 10 (Lecture 10) - Security Mechanisms
- **Tên bài**: Secure Group Multicast & ABAC Policy Simulator
- **Nhiệm vụ**: Cài đặt Key Controller quản lý cây khóa nhị phân LKH cho 8 client multicast, kết hợp AES-256-GCM và bộ luật ABAC.
- **Yêu cầu**:
  - Rekey khi Join/Leave với chi phí `O(log N)`.
  - Mã hóa payload multicast bằng AES-256-GCM với khóa gốc của nhóm.
  - ABAC kiểm tra Subject, Action và Time: cho phép khi Role là Publisher và giờ từ 08:00 đến 18:00.
  - Kiểm chứng: người đã rời không đọc được tin mới, người mới không đọc được tin cũ.
- **Sản phẩm cần nộp**: Mã nguồn key server và client, trace kiểm chứng forward/backward secrecy, báo cáo thiết kế.

**Cách chạy**
```powershell
cd Lab_10
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 10](./Lab_10/images/run.png)

Chi tiết: [README](./Lab_10/README.md) · [Báo cáo thiết kế](./Lab_10/REPORT.md)

### Lab 11: RESTful Order Management & OpenAPI Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 11 (Lecture 11) - Web Services and SOA
- **Tên bài**: RESTful Order Management & OpenAPI Simulator
- **Nhiệm vụ**: Xây dựng REST service quản lý đơn hàng đạt Richardson Level 2+, có tài liệu OpenAPI 3.0.
- **Yêu cầu**:
  - Tài nguyên `/api/v1/orders` với GET, POST, PUT, DELETE.
  - Đúng status code: 200, 201, 400, 404, 409.
  - Bộ lọc xác thực JWT Bearer Token.
  - HATEOAS `_links` cho các chuyển trạng thái Pay, Cancel, Ship.
  - Xuất file đặc tả OpenAPI 3.0 YAML hợp lệ.
- **Sản phẩm cần nộp**: Mã nguồn REST service, file OpenAPI 3.0 YAML, trace HTTP.

**Cách chạy**
```powershell
cd Lab_11
go run .          # kịch bản demo
go run . serve    # server thật ở http://127.0.0.1:8081
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 11](./Lab_11/images/run.png)

Chi tiết: [README](./Lab_11/README.md) · [Báo cáo thiết kế](./Lab_11/REPORT.md)

### Lab 12: Distributed File System (NFS/HDFS) Simulator
**Mô tả bài tập**

- **Thuộc**: Chương 12 (Lecture 12) - Distributed File Systems
- **Tên bài**: Distributed File System (NFS/HDFS) Simulator
- **Nhiệm vụ**: Xây dựng server dạng socket (VFS/Metadata Manager) và 3 client.
- **Yêu cầu**:
  - Tạo File Handle và bảng tra cứu VFS.
  - Cache theo close-to-open, kiểm tra `mtime` khi hết TTL.
  - Nhân bản chunk 2x kiểu HDFS trên các thư mục DataNode mô phỏng.
  - In trace RPC giữa client và server ra console.
- **Sản phẩm cần nộp**: Mã nguồn server và client, trace tương tác RPC, báo cáo thiết kế.

**Cách chạy**
```powershell
cd Lab_12
go run .
go test -v ./...   # chạy kiểm thử
```

**Ảnh chụp màn hình**

![Kết quả chạy Lab 12](./Lab_12/images/run.png)

Chi tiết: [README](./Lab_12/README.md) · [Báo cáo thiết kế](./Lab_12/REPORT.md)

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
