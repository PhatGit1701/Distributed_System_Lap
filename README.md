# INT1405 - Hệ thống Phân tán - Lab 06: Quorum-Based Key-Value Store (Voting Rules)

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

## Bài tập
- **Thuộc**: Chương 6 (Lecture 06) - Consistency and Replication
- **Nhiệm vụ**: Cài đặt và kiểm chứng hai bất đẳng thức quorum của Gifford (`NR + NW > N` và `NW > N/2`) trên nhiều cấu hình đọc/ghi mô phỏng.

Mô tả đầy đủ, các bước cài đặt, cách chạy và ảnh chụp màn hình: **[Lab_06/README.md](./Lab_06/README.md)**

Chạy nhanh (cần Go 1.22 trở lên):
```powershell
git clone -b Lab_06 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap/Lab_06
go run .
```
