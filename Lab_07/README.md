# Lab 07 — Client-Centric Consistency Session Proxy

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
- **Thuộc**: Chương 7 (Lecture 07) - Consistency Models
- **Tên bài**: Client-Centric Session Proxy Simulator
- **Nhiệm vụ**: Cài đặt proxy đứng giữa ứng dụng client và 3 kho dữ liệu nhân bản (S1, S2, S3), theo dõi các session vector V_read và V_write.
- **Yêu cầu**:
  - Proxy theo dõi session vector của client.
  - Bảo đảm Monotonic Reads và Read-Your-Writes.
  - Mô phỏng độ trễ mạng và sự lệch nhau giữa các replica.
  - Khi client được chuyển tới replica cũ, proxy phải chờ hoặc lấy write set còn thiếu.
- **Sản phẩm cần nộp**: Mã nguồn proxy và replica, trace phục hồi replica cũ, báo cáo thiết kế.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- `SessionProxy` đứng giữa client và 3 replica `S1, S2, S3` (TCP). Các replica không tự đồng bộ nên lệch nhau; mỗi RPC có độ trễ giả lập 20 ms.
- **V_write** ghi nhận thao tác ghi của chính client → **Read-Your-Writes**.
- **V_read** ghi nhận bản mới nhất client từng đọc → **Monotonic Reads**.
- Trước mỗi lần đọc, nếu clock của replica chưa phủ được hai vector thì proxy **giữ lệnh đọc**, kéo đúng phần write set còn thiếu sang rồi mới đọc.
- Không tìm được write set trong 2 giây thì báo lỗi, không trả dữ liệu cũ.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_07 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_07
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 07](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Session Vector Tracking & Validation (40%) | `SessionProxy.Write()`, `Read()`, `Vec.Covers()` |
| Monotonic Reads & Read-Your-Writes (30%) | trace phần 1 và 2, có so sánh với đọc thẳng không qua proxy |
| Stale Replica Write-Set Fetching (20%) | `catchUp()`, `propagate()`, lệnh `FETCH_OPS` |
| Documentation & Design Report (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
