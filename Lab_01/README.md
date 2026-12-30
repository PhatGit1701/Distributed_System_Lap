# Lab 01 — Latency Hiding (Client-Server Form Validation)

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
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- **Task 1, Traditional**: chỉ kiểm tra ở Server, nhập sai email cũng tốn 1 RTT qua WAN.
- **Task 2, Latency Hiding**: gửi mã JavaScript xuống Client để kiểm tra định dạng trước. Dữ liệu sai bị chặn tại chỗ, 0 HTTP request.
- **Task 3**: bảng số 4 trên trang web tự tính chênh lệch trung bình giữa hai chế độ.
- Server vẫn kiểm tra lại mọi request, vì JavaScript ở Client có thể bị bỏ qua.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_01 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_01
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
Mở `http://127.0.0.1:8080`, bấm **Điền Email Sai** rồi **Gửi** ở cả hai chế độ.

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 01](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Architecture & Latency-Hiding Rationale (40%) | REPORT.md mục 1, 2, 4 |
| Client-Server Split & Interface Design (35%) | REPORT.md mục 3; `clientValidate()` trong `index.html`, `validate()` trong `main.go` |
| Phần rubric còn lại | Bảng rubric chụp bị cắt sau tiêu chí thứ 2, xem lại file gốc |

Báo cáo thiết kế: [REPORT.md](./REPORT.md)
