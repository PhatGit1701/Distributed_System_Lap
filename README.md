# INT1405 - Hệ thống Phân tán - Lab 12: Distributed File System (NFS/HDFS) Simulator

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
- **Thuộc**: Chương 12 (Lecture 12) - Distributed File Systems
- **Tên bài**: Distributed File System (NFS/HDFS) Simulator
- **Nhiệm vụ**: Xây dựng server dạng socket (VFS/Metadata Manager) và 3 client.
- **Yêu cầu**:
  - Tạo File Handle và bảng tra cứu VFS.
  - Cache theo close-to-open, kiểm tra `mtime` khi hết TTL.
  - Nhân bản chunk 2x kiểu HDFS trên các thư mục DataNode mô phỏng.
  - In trace RPC giữa client và server ra console.
- **Sản phẩm cần nộp**: Mã nguồn server và client, trace tương tác RPC, báo cáo thiết kế.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_12 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_12
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 12](./Lab_12/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_12/README.md)
- [Báo cáo thiết kế](./Lab_12/REPORT.md)
