# Lab 06 — Quorum-Based Key-Value Store (Gifford)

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
- **Thuộc**: Chương 6 (Lecture 06) - Consistency and Replication
- **Tên bài**: Quorum-Based Key-Value Store (Voting Rules)
- **Nhiệm vụ**: Cài đặt và kiểm chứng hai bất đẳng thức quorum của Gifford (`NR + NW > N` và `NW > N/2`) trên nhiều cấu hình đọc/ghi mô phỏng.
- **Yêu cầu**:
  - Kiểm tra đúng hai luật giao nhau của quorum.
  - Thử các kịch bản đọc nhiều, ghi nhiều và chịu lỗi khi replica sập.
  - Có tài liệu và trace console rõ ràng.
- **Sản phẩm cần nộp**: Chương trình kiểm tra quorum, các test case đọc nhiều và cân bằng, trace console.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- Mỗi replica 1 phiếu. Đọc cần `NR` phiếu, ghi cần `NW` phiếu, trên tổng `N`.
- **Luật 1** `NR + NW > N`: tập đọc luôn chung ít nhất 1 replica với lần ghi mới nhất, nên luôn thấy version mới nhất.
- **Luật 2** `NW > N/2`: hai lần ghi luôn chung ít nhất 1 replica, nên không thể có hai giá trị khác nhau cùng version.
- Đọc: hỏi `NR` replica, lấy version cao nhất. Ghi: xin đủ `NW` phiếu trước, rồi ghi version lớn nhất + 1.
- **Đánh đổi**: `NR` nhỏ thì đọc rẻ và chịu lỗi đọc tốt, nhưng ghi đắt và dễ bị chặn.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_06 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_06
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 06](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Gifford Quorum Inequality Validation (45%) | `Config.Validate()`; phần A; test vét cạn `TestValidatorMatchesExhaustiveBehaviour` |
| Read/Write Configuration Tests (35%) | phần B (read-heavy, write-heavy), phần D (crash tolerance) |
| Documentation & Trace Output (20%) | REPORT.md, output/trace.txt |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
