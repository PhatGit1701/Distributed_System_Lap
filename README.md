# INT1405 - Hệ thống Phân tán - Lab 11: RESTful Order Management & OpenAPI Simulator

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
- **Thuộc**: Chương 11 (Lecture 11) - Web Services and SOA
- **Tên bài**: RESTful Order Management & OpenAPI Simulator
- **Nhiệm vụ**: Xây dựng REST service quản lý đơn hàng đạt Richardson Level 2+, có tài liệu OpenAPI 3.0.
- **Yêu cầu**:
  - Tài nguyên `/api/v1/orders` với GET, POST, PUT, DELETE.
  - Đúng status code: 200, 201, 400, 404, 409.
  - Bộ lọc xác thực JWT Bearer Token.
  - HATEOAS `_links` cho các chuyển trạng thái Pay, Cancel, Ship.
  - Xuất file đặc tả OpenAPI 3.0 YAML hợp lệ.
- **Sản phẩm cần nộp**: Mã nguồn REST service, file OpenAPI 3.0 YAML, trace HTTP.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_11 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab 11 dùng thư viện Gin, nên lần chạy đầu cần có mạng để Go tự tải về.

## 4. Cách chạy chương trình
```powershell
cd Lab_11
go run .          # kịch bản demo
go run . serve    # server thật ở http://127.0.0.1:8081
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 11](./Lab_11/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_11/README.md)
- [Báo cáo thiết kế](./Lab_11/REPORT.md)
