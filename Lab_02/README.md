# Lab 02 — Communication & Naming (RPC Stub + Mini Chord DHT)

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
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- **RPC stub tự viết**: client stub đóng gói tham số thành khung `[4 byte độ dài][JSON]`, server stub mở gói và gọi thủ tục cục bộ.
- **Mini-DHT**: tên dịch vụ được băm SHA-1 lên vòng 0..255, khóa `k` lưu tại successor của `k`.
- **Finger Table**: mỗi bước nhảy tới finger xa nhất nên tra cứu mất `O(log N)` hop. Có cả **iterative** và **recursive**.
- **Messaging client**: gửi message theo tên. Khi đích đổi IP và đăng ký lại, client vẫn tìm được.
- **Chịu lỗi**: mỗi bản ghi có 2 bản sao trên successor list, node chủ sập vẫn tra cứu được.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_02 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_02
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 02](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| RPC Stub / DNS Zone Configuration (40%) | `Call()`, `Serve()`, `writeFrame()`, `readFrame()`; chọn hướng RPC stub |
| Resolution & Query Trace Verification (40%) | trace mục [2] iterative, [3] recursive, [4] RPC end-to-end |
| Short Lab Summary (20%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
