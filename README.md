# INT1405 - Hệ thống Phân tán - Lab 05: Two-Phase Commit (2PC) Simulator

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
- **Thuộc**: Chương 5 (Lecture 05) - Transactions and Fault Tolerance
- **Nhiệm vụ**: Cài đặt 1 Coordinator và 3 Participant dạng socket server, có Write-Ahead Logging đồng bộ và phục hồi khi abort/khởi động lại.

Mô tả đầy đủ, các bước cài đặt, cách chạy và ảnh chụp màn hình: **[Lab_05/README.md](./Lab_05/README.md)**

Chạy nhanh (cần Go 1.22 trở lên):
```powershell
git clone -b Lab_05 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap/Lab_05
go run .
```
