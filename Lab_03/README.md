# Lab 03 — Logical Clock Simulator (Lamport & Vector Clocks)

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
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- 3 worker `P0, P1, P2` là 3 goroutine, mỗi worker giữ đồng hồ riêng và chỉ trao đổi qua channel.
- **Lamport**: Local/Send `L = L + 1`; Receive `L = max(L, L_msg) + 1`.
- **Vector**: Receive lấy max từng phần tử rồi `V[i]++`.
- **Conflict** `A || B` khi không có `A <= B` và cũng không có `B <= A`. Khi nhận message, chương trình so vector của message với vector cục bộ **trước khi merge**.
- Phần A chạy đúng trace trong slide, phần B là bộ sinh sự kiện ngẫu nhiên.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_03 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này chỉ dùng thư viện chuẩn, không cần cài thêm gói nào.

**Chạy chương trình**
```powershell
cd Lab_03
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
Chạy lại đúng một kịch bản ngẫu nhiên: `go run . -seed 42 -events 10`. Cùng seed cho cùng lựa chọn của từng worker, nhưng thứ tự xen kẽ giữa các worker vẫn do bộ lập lịch quyết định.

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 03](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Lamport Clock Update Mechanics (25%) | `tick()`, `Receive()`; test `TestReceiveRules` |
| Vector Clock Merge Logic (35%) | `Merge()`; test `TestRandomSimulationInvariants` |
| Concurrency Conflict Detection (20%) | `IsConcurrent()`, `Event.Conflict()` |
| Code Quality & Logging (20%) | `sink()`, output/trace.txt |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
