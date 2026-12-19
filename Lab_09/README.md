# Lab 09 — Secure RPC & KDC Authentication Proxy Simulator

## 1. Ý tưởng trình bày (4 lớp bảo mật cốt lõi)
1. **Xác thực Needham-Schroeder qua KDC**: Client không gửi mật khẩu cho Server; KDC sinh khóa phiên `K_AB` và gói vào `Ticket_Bob` (mã hóa bằng khóa chủ của `Server_Bob`), sau đó hai bên xác thực lẫn nhau bằng thử thách `R_B -> R_B - 1`.
2. **Bảo mật nội dung (Confidentiality)**: Dữ liệu RPC (`Write('Balance', 500)`) được mã hóa bằng **AES-256-CBC** với khóa phiên `K_AB` và IV ngẫu nhiên.
3. **Toàn vẹn dữ liệu (Integrity)**: Đính kèm chữ ký **HMAC-SHA256** trên `IV:Ciphertext`; mọi sửa đổi trên đường truyền bị từ chối ngay.
4. **Chống phát lại (Anti-Replay)**: Gắn `Nonce` duy nhất bên trong bản mã RPC; Server lưu tập Nonce đã dùng và chặn ngay gói tin bị kẻ tấn công replay.

## 2. Cách chạy
```powershell
cd Lab_09
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
