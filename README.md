# INT1405 - Hệ thống Phân tán - Lab 04: Distributed Leader Election Simulator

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
- **Thuộc**: Chương 4 (Lecture 04) - Processes and Coordination
- **Tên bài**: Distributed Leader Election Simulator
- **Nhiệm vụ**: Cài đặt 5 tiến trình socket (P1..P5) bầu coordinator, có giả lập coordinator bị sập.
- **Yêu cầu**:
  - Cài đặt thuật toán Bully hoặc Ring Election.
  - Giả lập sự cố bằng cách dừng leader P5.
  - Các node còn lại phát hiện timeout và bầu leader mới P4.
- **Sản phẩm cần nộp**: Mã nguồn chạy được, log trace bầu cử, báo cáo thiết kế kiến trúc 2 trang.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_04 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_04
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 04](./Lab_04/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_04/README.md)
- [Báo cáo thiết kế](./Lab_04/REPORT.md)
