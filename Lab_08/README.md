# Lab 08 — Distributed Gossip & Gifford Quorum Simulator

## 1. Ý tưởng trình bày (3 ý cốt lõi)
- **Gifford Quorum (`N = 5`, `N_R = 3`, `N_W = 3`)**:
  - Thỏa 2 điều kiện: `N_R + N_W > N` (tập đọc luôn giao tập ghi mới nhất) và `2 * N_W > N` (hai lần ghi không xung đột).
  - Chỉ cần ghi xong ở 3 node (`S1..S3`) là trả thành công ngay, `S4` và `S5` tạm thời cũ (Ver 0).
- **Push-Pull Anti-Entropy Gossip**: Định kỳ mỗi node chọn ngẫu nhiên 1 peer để trao đổi hai chiều bảng `{key -> value, version, is_tombstone}`, giữ lại bản có `version` lớn hơn -> toàn mạng hội tụ theo `O(log N)` vòng.
- **Tombstone (Death Certificate)**: Khi xóa khóa, hệ thống không xóa trắng khỏi RAM mà ghi `is_tombstone = true` với `Version` tăng lên (Ver 2), ngăn các node cũ (`Ver 1`) làm "sống lại" dữ liệu đã xóa khi Gossip.

## 2. Cách chạy
```powershell
cd Lab_08
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
