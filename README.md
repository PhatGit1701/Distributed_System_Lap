# INT1405 - Hệ thống Phân tán - Lab 07: Client-Centric Session Proxy Simulator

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
- **Thuộc**: Chương 7 (Lecture 07) - Consistency Models
- **Tên bài**: Client-Centric Session Proxy Simulator
- **Nhiệm vụ**: Cài đặt proxy đứng giữa ứng dụng client và 3 kho dữ liệu nhân bản (S1, S2, S3), theo dõi các session vector V_read và V_write.
- **Yêu cầu**:
  - Proxy theo dõi session vector của client.
  - Bảo đảm Monotonic Reads và Read-Your-Writes.
  - Mô phỏng độ trễ mạng và sự lệch nhau giữa các replica.
  - Khi client được chuyển tới replica cũ, proxy phải chờ hoặc lấy write set còn thiếu.
- **Sản phẩm cần nộp**: Mã nguồn proxy và replica, trace phục hồi replica cũ, báo cáo thiết kế.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_07 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_07
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 07](./Lab_07/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_07/README.md)
- [Báo cáo thiết kế](./Lab_07/REPORT.md)
