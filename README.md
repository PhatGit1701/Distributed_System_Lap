# INT1405 - Hệ thống Phân tán - Lab 07: Client-Centric Session Proxy Simulator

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
- **Thuộc**: Chương 7 (Lecture 07) - Consistency Models
- **Nhiệm vụ**: Cài đặt proxy đứng giữa ứng dụng client và 3 kho dữ liệu nhân bản (S1, S2, S3), theo dõi các session vector V_read và V_write.

Mô tả đầy đủ, các bước cài đặt, cách chạy và ảnh chụp màn hình: **[Lab_07/README.md](./Lab_07/README.md)**

Chạy nhanh (cần Go 1.22 trở lên):
```powershell
git clone -b Lab_07 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap/Lab_07
go run .
```
