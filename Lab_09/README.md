# Lab 09 — Secure RPC & KDC Authentication Proxy

## 1. Ý tưởng trình bày
- 3 thành phần giao tiếp qua socket: **KDC**, **Client_Alice**, **Server_Bob**.
- **Needham-Schroeder**: KDC sinh khóa phiên `K_AB`, gói trong ticket chỉ Bob mở được. Bob thử thách bằng `R_B`, Alice trả `R_B - 1`.
- **Secure RPC**: AES-256-CBC với `K_AB`, IV ngẫu nhiên, kèm HMAC-SHA256 ở **cả request lẫn response**. Kiểm tra HMAC trước, giải mã sau.
- **Chống replay**: mỗi RPC có nonce ngẫu nhiên nằm trong phần mã hóa, Server từ chối nonce đã gặp.

## 2. Cách chạy
```powershell
cd Lab_09
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| KDC Handshake & Ticket Generation (35%) | `KDC.handle()`, `Client.Connect()`, `AUTH_HELLO`, `AUTH_VERIFY` |
| AES Encryption & HMAC Channel (30%) | `seal()`, `open()`, `computeMAC()` |
| Nonce Replay Mitigation (25%) | `session.used`; trace phần 3 |
| Documentation & Code Structure (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
