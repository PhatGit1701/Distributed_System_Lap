# Lab 09 — Secure RPC & KDC Authentication Proxy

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
- **Thuộc**: Chương 9 (Lecture 09) - Security Concepts
- **Tên bài**: Secure RPC & KDC Authentication Proxy Simulator
- **Nhiệm vụ**: Cài đặt 3 tiến trình socket: KDC Daemon, Client và Secure Resource Server.
- **Yêu cầu**:
  - Chuỗi cấp ticket Needham-Schroeder.
  - Mã hóa payload RPC bằng AES-CBC với khóa phiên K_AB.
  - Đính kèm HMAC-SHA256 vào mọi message RPC.
  - Kiểm tra nonce để phát hiện và từ chối gói RPC bị phát lại.
- **Sản phẩm cần nộp**: Mã nguồn 3 tiến trình, log RPC đã mã hóa và xác thực, báo cáo bảo mật.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- 3 thành phần giao tiếp qua socket: **KDC**, **Client_Alice**, **Server_Bob**.
- **Needham-Schroeder**: KDC sinh khóa phiên `K_AB`, gói trong ticket chỉ Bob mở được. Bob thử thách bằng `R_B`, Alice trả `R_B - 1`.
- **Secure RPC**: AES-256-CBC với `K_AB`, IV ngẫu nhiên, kèm HMAC-SHA256 ở **cả request lẫn response**. Kiểm tra HMAC trước, giải mã sau.
- **Chống replay**: mỗi RPC có nonce ngẫu nhiên nằm trong phần mã hóa, Server từ chối nonce đã gặp.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_09 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_09
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 09](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| KDC Handshake & Ticket Generation (35%) | `KDC.handle()`, `Client.Connect()`, `AUTH_HELLO`, `AUTH_VERIFY` |
| AES Encryption & HMAC Channel (30%) | `seal()`, `open()`, `computeMAC()` |
| Nonce Replay Mitigation (25%) | `session.used`; trace phần 3 |
| Documentation & Code Structure (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
