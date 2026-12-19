# Lab 07 — Client-Centric Consistency Session Proxy

## 1. Ý tưởng trình bày (3 ý cốt lõi)
- **Kiến trúc**: `SessionProxy` đứng giữa Client và 3 replica `S1, S2, S3` chạy TCP socket độc lập (chưa kịp đồng bộ nền với nhau).
- **Hai Session Vector của Client**:
  - `V_write`: ghi nhận các thao tác ghi của chính client -> đảm bảo **Read-Your-Writes** (`S_clock >= V_write`).
  - `V_read`: ghi nhận phiên bản mới nhất client từng đọc -> đảm bảo **Monotonic Reads** (`S_clock >= V_read`, không bao giờ đọc lùi về dữ liệu cũ hơn).
- **Cơ chế sửa replica cũ (Catch-up)**: Khi client chuyển sang replica có `Clock < max(V_write, V_read)`, Proxy tự động kéo các `WriteOp` còn thiếu từ replica nguồn đắp sang rồi mới thực hiện lệnh đọc.

## 2. Cách chạy
```powershell
cd Lab_07
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
