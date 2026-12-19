# Lab 12 — Distributed File System (NFS & HDFS Simulator)

## 1. Ý tưởng trình bày (3 cơ chế cốt lõi)
- **NFS File Handle & VFS Lookup**: Client không thao tác bằng chuỗi đường dẫn dài ở mọi RPC mà gọi `LOOKUP('/docs/file.txt')` một lần để nhận **File Handle** định danh cố định (ví dụ `0x...`).
- **Close-to-Open Consistency & `mtime` TTL Cache**:
  - Client lưu cache cục bộ kèm `mtime` và thời hạn `TTL`.
  - Khi `CLIENT_2` sửa file và đóng (`WRITE & CLOSE`), Server tăng `mtime`. Khi `TTL` của `CLIENT_1` hết hạn, `CLIENT_1` gọi `GETATTR` phát hiện `mtime` thay đổi -> tự động **invalidate cache** và tải nội dung mới.
- **HDFS Chunk Slicing & 2x Replication Recovery**: File được cắt thành các chunk nhỏ và lưu **2 bản sao** trên các thư mục `DataNode_1..3`. Khi `DataNode_2` sập, `HDFS_MASTER` phát hiện các chunk bị thiếu bản sao (`1x < 2x`) và tự động copy bù sang DataNode còn sống.

## 2. Cách chạy
```powershell
cd Lab_12
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
