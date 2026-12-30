# Lab 08 — Distributed Gossip & Quorum KV Store

## 1. Ý tưởng trình bày
- 5 replica `S1..S5` qua TCP. Bộ nhớ: `key -> {value, version_number, is_tombstone}`.
- **Gifford Quorum**: `NR`, `NW` chỉnh được khi chạy, sai luật thì bị từ chối. Ghi chỉ thành công khi đếm đủ `NW` ACK thật.
- **Push-Pull Anti-Entropy**: mỗi 2 giây, mỗi replica chọn ngẫu nhiên một peer, gửi state của mình và nhận lại state đã gộp.
- **Tombstone**: xóa là ghi Death Certificate với version cao hơn, nên bản cũ còn sót ở node khác không làm dữ liệu sống lại.

## 2. Cách chạy
```powershell
cd Lab_08
go run .
go run . -nr 1 -nw 5          # đổi quorum
go run . -nr 2 -nw 2          # bị từ chối
go run . -interval 500ms      # gossip nhanh hơn khi demo
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Gifford Quorum Voting (35%) | `NewClient()`, `read()`, `write()` |
| Anti-Entropy Sync Logic (30%) | `PushPull()`, `StartGossip()`, `merge()` |
| Tombstone Handling (25%) | `Delete()`, `newerThan()`; trace phần 3 và 4 |
| Documentation (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
