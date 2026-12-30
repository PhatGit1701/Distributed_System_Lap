# INT1405 - Hệ thống Phân tán - Lab 10: Secure Group Multicast & ABAC Policy Simulator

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
- **Thuộc**: Chương 10 (Lecture 10) - Security Mechanisms
- **Tên bài**: Secure Group Multicast & ABAC Policy Simulator
- **Nhiệm vụ**: Cài đặt Key Controller quản lý cây khóa nhị phân LKH cho 8 client multicast, kết hợp AES-256-GCM và bộ luật ABAC.
- **Yêu cầu**:
  - Rekey khi Join/Leave với chi phí `O(log N)`.
  - Mã hóa payload multicast bằng AES-256-GCM với khóa gốc của nhóm.
  - ABAC kiểm tra Subject, Action và Time: cho phép khi Role là Publisher và giờ từ 08:00 đến 18:00.
  - Kiểm chứng: người đã rời không đọc được tin mới, người mới không đọc được tin cũ.
- **Sản phẩm cần nộp**: Mã nguồn key server và client, trace kiểm chứng forward/backward secrecy, báo cáo thiết kế.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_10 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_10
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 10](./Lab_10/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_10/README.md)
- [Báo cáo thiết kế](./Lab_10/REPORT.md)
