# Lab 12: Thiết kế Distributed File System Simulator

## 1. Kiến trúc

```
 CLIENT_1    CLIENT_2    CLIENT_3        mỗi client có cache riêng (data, mtime, TTL)
     \           |           /
      \  LOOKUP, CREATE, GETATTR, READ, WRITE (JSON qua TCP)
       v         v         v
   +-------------------------------+
   | SERVER: bảng VFS              |
   |  đường dẫn -> inode <- handle |
   +---------------+---------------+
                   v
   +-------------------------------+
   | HDFS MASTER: chunk -> node    |  quét DataNode mỗi 50 ms
   +------+---------+---------+----+
          v         v         v
     DataNode_1 DataNode_2 DataNode_3    thư mục chứa file chunk_N.blk
```

## 2. File handle

`handle = HMAC(khóa bí mật của server, số inode)`. Với client đó chỉ là một chuỗi vô nghĩa. READ, WRITE, GETATTR chỉ nhận handle; handle lạ trả `ESTALE`, đường dẫn không tồn tại trả `ENOENT`.

## 3. Nhất quán cache

| Thao tác | RPC gửi đi |
| :--- | :--- |
| Open | LOOKUP + GETATTR, dù TTL còn hạn |
| Read, TTL còn hạn, đã có dữ liệu | không có |
| Read, TTL hết hạn, mtime không đổi | GETATTR |
| Read, TTL hết hạn, mtime đã đổi | GETATTR + READ, hủy cache cũ |
| Write | không có, chỉ ghi vào cache |
| Close | WRITE nếu có thay đổi |

Trace phần 2 cho thấy cái giá của TTL: sau khi CLIENT_2 đóng file, CLIENT_1 vẫn đọc bản cũ tới khi TTL (500 ms) hết. Phần 3 cho thấy CLIENT_3 mở lại file thì thấy bản mới, đúng nghĩa close-to-open.

## 4. Nhân bản

Ghi file tạo chunk mới trước, đổi inode, rồi mới xóa chunk cũ, nên lỗi giữa chừng không làm mất bản đang dùng. Khi thư mục của một DataNode biến mất, Master đánh dấu node hỏng và chép mỗi chunk thiếu bản sao sang node còn sống. Đọc tự chuyển sang bản sao thứ hai nếu bản đầu không đọc được.

Test: file 100 byte thành 7 chunk và 14 block. Xóa DataNode_2, hệ thống trở lại 14 block. Xóa tiếp DataNode_1, file vẫn đọc nguyên vẹn.

## 5. Giới hạn

- Hai client cùng ghi thì bản đóng sau thắng (last writer wins), giống NFS không có khóa file.
- Chunk 16 byte chỉ để quan sát, HDFS thật dùng 128 MB và nhân bản 3x.
- Metadata nằm trong RAM; server là điểm lỗi đơn, như NameNode không có HA.
- Dữ liệu đi qua server, còn client HDFS thật đọc thẳng từ DataNode.
