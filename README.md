# INT1405 - Hệ thống Phân tán - Lab 08: Distributed Gossip & Quorum KV Store Simulator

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
- **Thuộc**: Chương 8 (Lecture 08) - Consistency Protocols and Quorum Systems
- **Nhiệm vụ**: Cài đặt 5 replica server (S1..S5) qua TCP/UDP socket, kết hợp Gifford Quorum, gossip và tombstone.

Mô tả đầy đủ, các bước cài đặt, cách chạy và ảnh chụp màn hình: **[Lab_08/README.md](./Lab_08/README.md)**

Chạy nhanh (cần Go 1.22 trở lên):
```powershell
git clone -b Lab_08 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap/Lab_08
go run .
```
