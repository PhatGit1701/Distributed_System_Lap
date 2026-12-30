# Lab 05 — Two-Phase Commit (2PC) & WAL Recovery

## 1. Ý tưởng trình bày
- **Pha 1**: Coordinator ghi `START_2PC`, gửi `VOTE_REQUEST` tới 3 Participant. Một phiếu `VOTE_ABORT` hoặc một timeout là hủy.
- **Pha 2**: ghi quyết định xuống WAL và `fsync` **trước**, sau đó mới gửi đi.
- **Tx 101**: P3 bị lock conflict nên `GLOBAL_ABORT`. **Tx 102**: cả 3 đồng ý. **Tx 103**: P2 sập sau khi bỏ phiếu YES.
- **Phục hồi**: P2 khởi động lại như tiến trình mới, chỉ còn file `P2.wal`. Dòng cuối là `VOTE_COMMIT` nên phải hỏi Coordinator chứ không được tự quyết.

## 2. Cách chạy
```powershell
cd Lab_05
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
File WAL nằm ở `output/wal/`, mỗi lần chạy sẽ ghi lại từ đầu.

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| 2PC Protocol & State Machines (40%) | `ExecuteTx()`, `Participant.handle()`, bảng `stateOf` |
| Stable Storage WAL (30%) | `appendWAL()`, `replayWAL()`; file trong `output/wal/` |
| Failure Injection & Log Recovery (20%) | `LockConflictTx`, `CrashAfterVote`, `Recover()` |
| Design Report (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
