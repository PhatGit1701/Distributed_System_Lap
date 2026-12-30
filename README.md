# INT1405 - Hệ thống Phân tán - Lab 06: Quorum-Based Key-Value Store (Voting Rules)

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
- **Thuộc**: Chương 6 (Lecture 06) - Consistency and Replication
- **Tên bài**: Quorum-Based Key-Value Store (Voting Rules)
- **Nhiệm vụ**: Cài đặt và kiểm chứng hai bất đẳng thức quorum của Gifford (`NR + NW > N` và `NW > N/2`) trên nhiều cấu hình đọc/ghi mô phỏng.
- **Yêu cầu**:
  - Kiểm tra đúng hai luật giao nhau của quorum.
  - Thử các kịch bản đọc nhiều, ghi nhiều và chịu lỗi khi replica sập.
  - Có tài liệu và trace console rõ ràng.
- **Sản phẩm cần nộp**: Chương trình kiểm tra quorum, các test case đọc nhiều và cân bằng, trace console.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_06 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_06
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 06](./Lab_06/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_06/README.md)
- [Báo cáo thiết kế](./Lab_06/REPORT.md)
