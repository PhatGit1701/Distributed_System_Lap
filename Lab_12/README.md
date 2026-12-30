# Lab 12 — Distributed File System (NFS + HDFS)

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
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- 1 server (VFS + HDFS Master) và 3 client qua TCP. Mọi RPC đều được in ở dòng `[SERVER] RPC ...`.
- **File Handle**: `LOOKUP` đường dẫn một lần, sau đó chỉ dùng handle. Handle được tạo từ khóa bí mật của server nên client không tự chế được.
- **Close-to-Open**: `Close` đẩy dữ liệu lên server, `Open` luôn hỏi lại `mtime`. Giữa hai lần đó, `Read` dùng cache tới khi hết TTL.
- **HDFS 2x**: file cắt thành chunk 16 byte, mỗi chunk nằm trên 2 DataNode. Mất một DataNode thì Master tự phát hiện và nhân bản lại.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_12 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_12
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 12](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| NFS File Handle & VFS Lookup (30%) | `handleOf()`, `Server.handle()`, bảng `vfs` và `byHandle` |
| Close-to-Open & TTL (30%) | `Open()`, `Read()`, `CloseFile()`, `revalidate()` |
| HDFS Chunk Slicing & Recovery (25%) | `Store()`, `scan()` |
| Code Quality & Design Report (15%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
