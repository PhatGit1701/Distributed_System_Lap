# Lab 10 — Secure Group Multicast (LKH) & ABAC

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
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- Key Server giữ cây khóa nhị phân cho 8 thành viên (h = 3). Mỗi client giữ khóa lá, các KEK trên đường đi và khóa gốc `K_0`.
- **Join: 3 khối** (`h`). Khóa mới của mỗi nút được mã hóa bằng khóa cũ của chính nút đó.
- **Leave: 5 khối** (tối đa `2h = 6`). Khóa mới được mã hóa bằng khóa các nút con, bỏ lá vừa rời.
- Nội dung multicast mã hóa AES-256-GCM bằng `K_0`.
- **ABAC**: cho phép khi `Role == Publisher`, `Action == MULTICAST` và giờ trong khoảng 08:00 đến 18:00.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_10 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_10
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 10](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| LKH Binary Tree & Rekeying (35%) | `KeyServer.join()`, `leave()`, `Client.receive()` |
| AES Multicast Encryption (30%) | `seal()`, `open()`; trace `[VERIFY]` |
| ABAC Policy Engine (25%) | `Evaluate()`; trace phần 3 |
| Code Structure & Design Report (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
