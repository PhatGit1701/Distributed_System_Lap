# INT1405 - Hệ thống Phân tán - Lab 08: Distributed Gossip & Quorum KV Store Simulator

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
- **Thuộc**: Chương 8 (Lecture 08) - Consistency Protocols and Quorum Systems
- **Tên bài**: Distributed Gossip & Quorum KV Store Simulator
- **Nhiệm vụ**: Cài đặt 5 replica server (S1..S5) qua TCP/UDP socket, kết hợp Gifford Quorum, gossip và tombstone.
- **Yêu cầu**:
  - Quorum voting với NR, NW cấu hình được, trả về bản có version cao nhất.
  - Push-Pull Anti-Entropy: mỗi 2 giây mỗi replica chọn ngẫu nhiên một peer để đồng bộ.
  - Dùng Death Certificate (tombstone) cho dữ liệu đã xóa.
  - Cấu trúc bộ nhớ: key -> {value, version_number, is_tombstone}.
- **Sản phẩm cần nộp**: Mã nguồn replica và proxy, log hội tụ anti-entropy và tombstone, báo cáo thiết kế.

## 3. Các bước cài đặt
1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_08 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```

## 4. Cách chạy chương trình
```powershell
cd Lab_08
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 08](./Lab_08/images/run.png)

## 6. Tài liệu kèm theo
- [Ý tưởng cài đặt và đối chiếu rubric](./Lab_08/README.md)
- [Báo cáo thiết kế](./Lab_08/REPORT.md)
