# Lab 05 — Two-Phase Commit (2PC) & WAL Crash Recovery

## 1. Ý tưởng trình bày (3 ý cốt lõi)
- **Hai pha của 2PC**:
  1. **Pha 1 (Voting)**: Coordinator ghi `START_2PC` vào WAL rồi gửi `VOTE_REQUEST` cho `P1, P2, P3`. Chỉ khi **cả 3 trả `VOTE_COMMIT`** mới commit; chỉ cần 1 phiếu `VOTE_ABORT` (như `Tx 101`) là toàn bộ `GLOBAL_ABORT`.
  2. **Pha 2 (Decision)**: Coordinator ghi quyết định bền vững (`GLOBAL_COMMIT` / `GLOBAL_ABORT`) xuống WAL bằng `File.Sync()` rồi gửi cho tất cả Participant.
- **Phục hồi từ WAL (`Tx 103`)**: Khi `P2` đã ghi `VOTE_COMMIT` vào WAL rồi bị sập trước khi nhận quyết định, `P2` ở trạng thái *Uncertain* (không được tự ý abort). Khi reboot, `P2` đọc lại WAL, hỏi Coordinator (`DECISION_REQ`) và hoàn tất `GLOBAL_COMMIT`.

## 2. Cách chạy
```powershell
cd Lab_05
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
