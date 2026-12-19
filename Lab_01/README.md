# Lab 01 — Latency Hiding (Che Giấu Độ Trễ Mạng WAN)

## 1. Ý tưởng trình bày (3 ý cốt lõi)
- **Vấn đề (Task 1 - Traditional)**: Nếu chỉ kiểm tra dữ liệu ở Server, một lỗi nhập liệu đơn giản (sai email) cũng tốn nguyên 1 vòng RTT qua mạng WAN (~1000ms) và làm tốn tài nguyên Server.
- **Giải pháp (Task 2 - Latency Hiding)**: Đưa bước kiểm tra sơ bộ ra Client (JavaScript). Dữ liệu sai bị chặn ngay lập tức (**~0ms**, **0 HTTP request**).
- **Bảo mật**: Khi dữ liệu hợp lệ ở Client, request gửi lên Server vẫn được hàm `validate()` ở Server kiểm tra lại lần 2 để chống giả mạo request.

## 2. Cách chạy
```powershell
cd Lab_01
go run .
```
Sau đó mở trình duyệt tại `http://127.0.0.1:8080`, bấm thử **Điền Email Sai** ở cả 2 chế độ để so sánh bảng thời gian phản hồi (`~1000ms` vs `~0.1ms`).

Chạy kiểm thử tự động:
```powershell
go test -v ./...
```
