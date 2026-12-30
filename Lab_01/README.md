# Lab 01 — Latency Hiding (Client-Server Form Validation)

## 1. Ý tưởng trình bày
- **Task 1, Traditional**: chỉ kiểm tra ở Server, nhập sai email cũng tốn 1 RTT qua WAN.
- **Task 2, Latency Hiding**: gửi mã JavaScript xuống Client để kiểm tra định dạng trước. Dữ liệu sai bị chặn tại chỗ, 0 HTTP request.
- **Task 3**: bảng số 4 trên trang web tự tính chênh lệch trung bình giữa hai chế độ.
- Server vẫn kiểm tra lại mọi request, vì JavaScript ở Client có thể bị bỏ qua.

## 2. Cách chạy
```powershell
cd Lab_01
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
Mở `http://127.0.0.1:8080`, bấm **Điền Email Sai** rồi **Gửi** ở cả hai chế độ.

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Architecture & Latency-Hiding Rationale (40%) | REPORT.md mục 1, 2, 4 |
| Client-Server Split & Interface Design (35%) | REPORT.md mục 3; `clientValidate()` trong `index.html`, `validate()` trong `main.go` |
| Phần rubric còn lại | Bảng rubric chụp bị cắt sau tiêu chí thứ 2, xem lại file gốc |

Báo cáo thiết kế: [REPORT.md](./REPORT.md)
