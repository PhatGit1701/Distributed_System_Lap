# INT1405 - Hệ thống Phân tán - Lab 05: Two-Phase Commit (2PC) Simulator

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
- **Thuộc**: Chương 5 (Lecture 05) - Transactions and Fault Tolerance
- **Tên bài**: Two-Phase Commit (2PC) Simulator
- **Nhiệm vụ**: Cài đặt 1 Coordinator và 3 Participant dạng socket server, có Write-Ahead Logging đồng bộ và phục hồi khi abort/khởi động lại.
- **Yêu cầu**:
  - Đủ các chuyển trạng thái VOTE_REQUEST, GLOBAL_COMMIT, GLOBAL_ABORT.
  - Ghi đồng bộ thay đổi trạng thái xuống file WAL cục bộ trước khi gửi message.
  - Giả lập Participant bỏ phiếu ABORT và phục hồi từ log sau khi khởi động lại.
- **Sản phẩm cần nộp**: Mã nguồn coordinator và participant, file WAL, trace giả lập sự cố, báo cáo thiết kế.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_05 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_05
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 05](./Lab_05/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_05/README.md)
- [Báo cáo thiết kế](./Lab_05/REPORT.md)
