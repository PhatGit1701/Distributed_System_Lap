# Lab 07 — Client-Centric Consistency Session Proxy

## 1. Ý tưởng trình bày
- `SessionProxy` đứng giữa client và 3 replica `S1, S2, S3` (TCP). Các replica không tự đồng bộ nên lệch nhau; mỗi RPC có độ trễ giả lập 20 ms.
- **V_write** ghi nhận thao tác ghi của chính client → **Read-Your-Writes**.
- **V_read** ghi nhận bản mới nhất client từng đọc → **Monotonic Reads**.
- Trước mỗi lần đọc, nếu clock của replica chưa phủ được hai vector thì proxy **giữ lệnh đọc**, kéo đúng phần write set còn thiếu sang rồi mới đọc.
- Không tìm được write set trong 2 giây thì báo lỗi, không trả dữ liệu cũ.

## 2. Cách chạy
```powershell
cd Lab_07
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Session Vector Tracking & Validation (40%) | `SessionProxy.Write()`, `Read()`, `Vec.Covers()` |
| Monotonic Reads & Read-Your-Writes (30%) | trace phần 1 và 2, có so sánh với đọc thẳng không qua proxy |
| Stale Replica Write-Set Fetching (20%) | `catchUp()`, `propagate()`, lệnh `FETCH_OPS` |
| Documentation & Design Report (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
