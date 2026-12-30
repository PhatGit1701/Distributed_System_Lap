# Lab 11: Thiết kế RESTful Order Service

## 1. Đường đi của request

```
HTTP request -> traceLog -> jwtFilter -> withOrder -> handler -> JSON + _links
                              | 401       | 400, 404    | 400, 409
```

## 2. API

| Method | Đường dẫn | Thành công | Lỗi |
| :--- | :--- | :--- | :--- |
| GET | /api/v1/orders | 200 | 401 |
| POST | /api/v1/orders | 201 + header Location | 400, 401 |
| GET | /api/v1/orders/{id} | 200 | 400, 401, 404 |
| PUT | /api/v1/orders/{id} | 200 | 400, 401, 404, 409 |
| DELETE | /api/v1/orders/{id} | 200 | 400, 401, 404, 409 |
| POST | /api/v1/orders/{id}/pay, /cancel, /ship | 200 | 400, 401, 404, 409 |
| GET | /openapi.yaml | 200 | không cần JWT |

Sai method trả 405. 400 là request sai dạng, 409 là request đúng dạng nhưng trạng thái đơn hàng không cho phép.

## 3. Trạng thái và link

```
            pay             ship
 CREATED ---------> PAID ---------> SHIPPED
    |
    | cancel
    v
 CANCELLED
```

| Trạng thái | `_links` ngoài `self` |
| :--- | :--- |
| CREATED | pay, cancel, update, delete |
| PAID | ship |
| SHIPPED | không có |
| CANCELLED | delete |

Client chỉ cần đi theo link có sẵn, không phải tự nhớ luật nghiệp vụ. Test thử mọi cặp trạng thái và thao tác: thao tác chạy được khi và chỉ khi link của nó xuất hiện.

## 4. JWT

Token gồm `header.payload.signature`, chữ ký là HMAC-SHA256. Server luôn tính HS256, không đọc `alg` trong header, nên không bị lừa bằng `alg: none`. So sánh chữ ký bằng `hmac.Equal` để tránh timing attack. Token hết hạn bị từ chối.

## 5. OpenAPI

`openapi.yaml` có schema cho request, response và lỗi. File đã qua `openapi-spec-validator`. Test `TestOpenAPIMatchesRouter` báo lỗi nếu thêm route mà quên cập nhật tài liệu, hoặc ngược lại.

## 6. Giới hạn

Dữ liệu nằm trong RAM. Không có endpoint đăng nhập: token do server in ra lúc khởi động. Khóa JWT mặc định chỉ để demo, đặt biến môi trường `JWT_SECRET` để thay.
