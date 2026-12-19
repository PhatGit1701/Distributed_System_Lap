# Lab 04 — Distributed Leader Election (Thuật Toán Bully)

## 1. Ý tưởng trình bày (3 bước cốt lõi)
- **Kiến trúc**: 5 tiến trình `P1..P5` mở TCP socket riêng trên `127.0.0.1`, độ ưu tiên theo ID (`P1 < P2 < P3 < P4 < P5`). Ban đầu `P5` là Leader.
- **Phát hiện lỗi (Heartbeat Timeout)**: Khi `P5` bị dừng (`Crash()`), `P2` gửi `PING` sang `P5` bị lỗi kết nối/timeout nên phát động bầu cử.
- **Luồng Bully**:
  1. `P2` gửi `ELECTION` tới các node có ID lớn hơn (`P3, P4, P5`).
  2. `P3` và `P4` trả lời `OK` (chặn `P2`) rồi tự phát động `ELECTION` lên trên.
  3. `P4` gửi `ELECTION` cho `P5` nhưng timeout -> `P4` biết mình là ID cao nhất còn sống -> thắng cử và broadcast `COORDINATOR` cho toàn mạng.

## 2. Cách chạy
```powershell
cd Lab_04
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
