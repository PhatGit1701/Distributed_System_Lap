# INT1405 - Hệ thống Phân tán - Lab 03: Logical Clock Simulator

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
- **Thuộc**: Chương 3 (Lecture 03) - Time and Synchronization
- **Tên bài**: Logical Clock Simulator
- **Nhiệm vụ**: Cài đặt 3 tiến trình dạng luồng chạy đồng thời (P0, P1, P2), giao tiếp qua hàng đợi thread-safe, có đồng hồ Lamport và Vector.
- **Yêu cầu**:
  - Lamport clock là một số nguyên, Vector clock là mảng 3 số nguyên.
  - Mỗi luồng sinh ngẫu nhiên sự kiện cục bộ, gửi message (kèm vector timestamp), nhận message (merge bằng max từng phần tử).
  - Tự động ghi log khi vector nhận được xung đột đồng thời với vector cục bộ.
  - Đồng bộ bằng hàng đợi message, không dùng biến toàn cục chia sẻ.
- **Sản phẩm cần nộp**: Mã nguồn chạy được, log sự kiện cho thấy cập nhật Lamport/Vector và các xung đột.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_03 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_03
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 03](./Lab_03/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_03/README.md)
- [Báo cáo thiết kế](./Lab_03/REPORT.md)
