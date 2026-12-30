# Lab 04 — Distributed Leader Election (Bully)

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
- **Thuộc**: Chương 4 (Lecture 04) - Processes and Coordination
- **Tên bài**: Distributed Leader Election Simulator
- **Nhiệm vụ**: Cài đặt 5 tiến trình socket (P1..P5) bầu coordinator, có giả lập coordinator bị sập.
- **Yêu cầu**:
  - Cài đặt thuật toán Bully hoặc Ring Election.
  - Giả lập sự cố bằng cách dừng leader P5.
  - Các node còn lại phát hiện timeout và bầu leader mới P4.
- **Sản phẩm cần nộp**: Mã nguồn chạy được, log trace bầu cử, báo cáo thiết kế kiến trúc 2 trang.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- 5 tiến trình `P1..P5` giao tiếp qua TCP socket, ID lớn nhất còn sống làm leader. Ban đầu là `P5`.
- **Phát hiện lỗi tự động**: mỗi node chạy vòng heartbeat `PING` leader, quá 150 ms không trả lời thì phát động bầu cử.
- **Bully**: gửi `ELECTION` lên các ID lớn hơn. Có ai trả `OK` thì nhường, không ai trả lời thì tự thắng và gửi `COORDINATOR`.
- Đã nhận `OK` mà chờ 1,5 giây không thấy `COORDINATOR` thì bầu lại, phòng khi node lớn hơn cũng sập giữa chừng.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_04 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_04
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 04](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Election Protocol Logic (40%) | `StartElection()`, `challenge()`, `serve()` |
| Automated Failure Detection (30%) | `heartbeatLoop()`; không có lệnh nào gọi bầu cử bằng tay |
| Execution Trace Output (20%) | output/trace.txt |
| Design Report (10%) | REPORT.md và bản Word 2 trang `REPORT.docx` |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
