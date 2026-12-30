# INT1405 - Hệ thống Phân tán - Lab 09: Secure RPC & KDC Authentication Proxy Simulator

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

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_09 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_09
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 09](./Lab_09/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_09/README.md)
- [Báo cáo thiết kế](./Lab_09/REPORT.md)
