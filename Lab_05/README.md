# Lab 05 — Two-Phase Commit (2PC) & WAL Recovery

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
- **Thuộc**: Chương 5 (Lecture 05) - Transactions and Fault Tolerance
- **Tên bài**: Two-Phase Commit (2PC) Simulator
- **Nhiệm vụ**: Cài đặt 1 Coordinator và 3 Participant dạng socket server, có Write-Ahead Logging đồng bộ và phục hồi khi abort/khởi động lại.
- **Yêu cầu**:
  - Đủ các chuyển trạng thái VOTE_REQUEST, GLOBAL_COMMIT, GLOBAL_ABORT.
  - Ghi đồng bộ thay đổi trạng thái xuống file WAL cục bộ trước khi gửi message.
  - Giả lập Participant bỏ phiếu ABORT và phục hồi từ log sau khi khởi động lại.
- **Sản phẩm cần nộp**: Mã nguồn coordinator và participant, file WAL, trace giả lập sự cố, báo cáo thiết kế.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- **Pha 1**: Coordinator ghi `START_2PC`, gửi `VOTE_REQUEST` tới 3 Participant. Một phiếu `VOTE_ABORT` hoặc một timeout là hủy.
- **Pha 2**: ghi quyết định xuống WAL và `fsync` **trước**, sau đó mới gửi đi.
- **Tx 101**: P3 bị lock conflict nên `GLOBAL_ABORT`. **Tx 102**: cả 3 đồng ý. **Tx 103**: P2 sập sau khi bỏ phiếu YES.
- **Phục hồi**: P2 khởi động lại như tiến trình mới, chỉ còn file `P2.wal`. Dòng cuối là `VOTE_COMMIT` nên phải hỏi Coordinator chứ không được tự quyết.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_05 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_05
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
File WAL nằm ở `output/wal/`, mỗi lần chạy sẽ ghi lại từ đầu.

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 05](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| 2PC Protocol & State Machines (40%) | `ExecuteTx()`, `Participant.handle()`, bảng `stateOf` |
| Stable Storage WAL (30%) | `appendWAL()`, `replayWAL()`; file trong `output/wal/` |
| Failure Injection & Log Recovery (20%) | `LockConflictTx`, `CrashAfterVote`, `Recover()` |
| Design Report (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
