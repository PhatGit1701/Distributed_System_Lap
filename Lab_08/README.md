# Lab 08 — Distributed Gossip & Quorum KV Store

## 1. Thông tin chung
| | |
| :--- | :--- |
| **Trường** | Khoa Công nghệ Thông tin 2, Học viện Công nghệ Bưu chính Viễn thông - Phân viện Thành phố Hồ Chí Minh |
| **Môn học phần** | INT1405 - Hệ thống Phân tán |
| **Giảng viên** | Lê Hà Thanh |
| **Mã sinh viên** | N23DCCN113 |
| **Họ và tên** | Trần Tấn Phát |
| **Email trường** | n23dccn113@student.ptithcm.edu.vn |
| **Email tạo repo** | tahpnatnart@gmail.com |

## 2. Mô tả bài tập
- **Thuộc**: Chương 8 (Lecture 08) - Consistency Protocols and Quorum Systems
- **Tên bài**: Distributed Gossip & Quorum KV Store Simulator
- **Nhiệm vụ**: Cài đặt 5 replica server (S1..S5) qua TCP/UDP socket, kết hợp Gifford Quorum, gossip và tombstone.
- **Yêu cầu**:
  - Quorum voting với NR, NW cấu hình được, trả về bản có version cao nhất.
  - Push-Pull Anti-Entropy: mỗi 2 giây mỗi replica chọn ngẫu nhiên một peer để đồng bộ.
  - Dùng Death Certificate (tombstone) cho dữ liệu đã xóa.
  - Cấu trúc bộ nhớ: key -> {value, version_number, is_tombstone}.
- **Sản phẩm cần nộp**: Mã nguồn replica và proxy, log hội tụ anti-entropy và tombstone, báo cáo thiết kế.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- 5 replica `S1..S5` qua TCP. Bộ nhớ: `key -> {value, version_number, is_tombstone}`.
- **Gifford Quorum**: `NR`, `NW` chỉnh được khi chạy, sai luật thì bị từ chối. Ghi chỉ thành công khi đếm đủ `NW` ACK thật.
- **Push-Pull Anti-Entropy**: mỗi 2 giây, mỗi replica chọn ngẫu nhiên một peer, gửi state của mình và nhận lại state đã gộp.
- **Tombstone**: xóa là ghi Death Certificate với version cao hơn, nên bản cũ còn sót ở node khác không làm dữ liệu sống lại.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_08 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_08
go run .
go run . -nr 1 -nw 5          # đổi quorum
go run . -nr 2 -nw 2          # bị từ chối
go run . -interval 500ms      # gossip nhanh hơn khi demo
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 08](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Gifford Quorum Voting (35%) | `NewClient()`, `read()`, `write()` |
| Anti-Entropy Sync Logic (30%) | `PushPull()`, `StartGossip()`, `merge()` |
| Tombstone Handling (25%) | `Delete()`, `newerThan()`; trace phần 3 và 4 |
| Documentation (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
