# INT1405 - Hệ thống Phân tán - Lab 02: Communication & Naming Lab (RPC / DNS)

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
- **Thuộc**: Chương 2 (Lecture 02) - Distributed Communication and Naming
- **Tên bài**: Communication & Naming Lab (RPC / DNS)
- **Nhiệm vụ**: Cấu hình RPC client-server stub cơ bản, hoặc kiểm tra phân giải DNS phân cấp. Theo slide: cài đặt mini-DHT registry và messaging client.
- **Yêu cầu**:
  - Dùng socket để các node giao tiếp với nhau.
  - Xây dựng finger table `O(log N)` để phân giải tên phẳng.
  - Hệ thống chịu lỗi: client vẫn tìm và nhắn tin được cho node dù node đổi địa chỉ IP.
- **Sản phẩm cần nộp**: RPC stub hoặc cấu hình DNS zone, trace truy vấn, tóm tắt kiểm chứng ngắn.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_02 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_02
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 02](./Lab_02/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_02/README.md)
- [Báo cáo thiết kế](./Lab_02/REPORT.md)
