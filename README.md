# INT1405 - Hệ thống Phân tán - Lab 01: Client-Server Form-Validation Split Layout / Architecting Latency Hiding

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
- **Thuộc**: Chương 1 (Lecture 01) - Overview
- **Tên bài**: Client-Server Form-Validation Split Layout / Architecting Latency Hiding
- **Nhiệm vụ**: Thiết kế và cài đặt kiến trúc client-server, chuyển phần kiểm tra dữ liệu nhập sang client để che giấu độ trễ mạng WAN.
- **Yêu cầu**:
  - Task 1: xây dựng form đăng ký kiểm tra ở phía server, quan sát độ trễ khứ hồi khi gửi dữ liệu sai.
  - Task 2: đưa mã JavaScript xuống client để kiểm tra định dạng dữ liệu trước khi gửi.
  - Task 3: đo và so sánh chênh lệch hiệu năng, ghi lại kiểm tra cục bộ giảm nhẹ được giả định sai nào trong 8 giả định của Peter Deutsch.
- **Sản phẩm cần nộp**: Sơ đồ kiến trúc, lập luận che giấu độ trễ, phân chia giao diện client/server.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_01 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_01
go run .   # sau đó mở http://127.0.0.1:8080
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 01](./Lab_01/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_01/README.md)
- [Báo cáo thiết kế](./Lab_01/REPORT.md)
