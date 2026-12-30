# Lab 12 — Distributed File System (NFS + HDFS)

## 1. Ý tưởng trình bày
- 1 server (VFS + HDFS Master) và 3 client qua TCP. Mọi RPC đều được in ở dòng `[SERVER] RPC ...`.
- **File Handle**: `LOOKUP` đường dẫn một lần, sau đó chỉ dùng handle. Handle được tạo từ khóa bí mật của server nên client không tự chế được.
- **Close-to-Open**: `Close` đẩy dữ liệu lên server, `Open` luôn hỏi lại `mtime`. Giữa hai lần đó, `Read` dùng cache tới khi hết TTL.
- **HDFS 2x**: file cắt thành chunk 16 byte, mỗi chunk nằm trên 2 DataNode. Mất một DataNode thì Master tự phát hiện và nhân bản lại.

## 2. Cách chạy
```powershell
cd Lab_12
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| NFS File Handle & VFS Lookup (30%) | `handleOf()`, `Server.handle()`, bảng `vfs` và `byHandle` |
| Close-to-Open & TTL (30%) | `Open()`, `Read()`, `CloseFile()`, `revalidate()` |
| HDFS Chunk Slicing & Recovery (25%) | `Store()`, `scan()` |
| Code Quality & Design Report (15%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)
