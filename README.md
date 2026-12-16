# lambda-go-demo — Demo cho "Serverless Computing with AWS Lambda & Go"

Một Lambda function viết bằng Go nhận đơn hàng (`Order`) và trả về biên nhận (`Receipt`).
Chạy được **ngay trên máy (localhost), không cần tài khoản AWS hay Docker** nhờ `localrun`, một trình giả lập nhỏ cho Lambda Runtime API.

## Cấu trúc

```
lambda-go-demo/
├── main.go            # Lambda function: Order struct, init(), handle(), lambda.Start()
├── main_test.go       # unit test cho handler + ví dụ field viết thường (slide 9)
├── localrun/main.go   # giả lập Lambda trên localhost (Invoke API + Runtime API)
└── events/            # event JSON mẫu
    ├── order.json
    ├── bad-order.json
    └── order2.json
```

## Slide ↔ code

| Slide | Nội dung | Trong demo |
|---|---|---|
| 4 | Event → Lambda → kết quả | `curl` gửi event → `localrun` → `handle()` → JSON trả về |
| 5 | Lambda tự scale | `localrun` chỉ mô phỏng **1 instance**; các request song song sẽ xếp hàng |
| 6 | `go build` → `bootstrap` → `provided.al2023` | mục **Deploy lên AWS** bên dưới |
| 7 | `lambda`, `lambdacontext` | `main.go` import cả hai (`lambdacontext` lấy RequestId) |
| 8 | Handler + `lambda.Start()` | `handle()` và `main()` trong `main.go` |
| 9 | Struct đọc input, field phải viết hoa | `type Order`; `TestLowercaseFieldStaysZero` |
| 10 | `init()` chạy một lần | log `init() runs once` in 1 lần; `instance_started_at` giống nhau ở mọi request (warm start) |
| 11 | `log` → CloudWatch | `localrun` in `START / END / REPORT Duration` giống CloudWatch Logs |
| 12 | Deploy 3 bước | mục **Deploy lên AWS** |

## Chạy demo trên máy (PowerShell)

Yêu cầu: Go 1.22+ (đã thử với Go 1.27.1).

```powershell
cd lambda-go-demo
go test -v ./...                              # 1. unit test
go build -o bin/function.exe .                # 2. build function (bản Windows để chạy local)
go build -o bin/localrun.exe ./localrun
.\bin\localrun.exe .\bin\function.exe         # 3. "Lambda" chạy tại http://127.0.0.1:9000
```

Mở terminal thứ hai để gửi event (trong PowerShell phải dùng `curl.exe`, không dùng alias `curl`):

```powershell
$U = "http://127.0.0.1:9000/2015-03-31/functions/function/invocations"
curl.exe -s -d "@events/order.json" $U        # đơn hợp lệ
curl.exe -s -i -d "@events/bad-order.json" $U # lỗi -> header X-Amz-Function-Error
curl.exe -s -d "@events/order2.json" $U       # warm start: instance_started_at không đổi
```

Output thật đã chạy (rút gọn):

```
{"order_id":"A1","message":"Order A1: Book, 25.50 USD accepted","instance_started_at":"2026-12-10T09:28:34.5389836+07:00"}
X-Amz-Function-Error: Unhandled
{"errorMessage":"invalid order: order_id required and amount must be > 0","errorType":"errorString"}
```

Log ở terminal của `localrun`:

```
localrun listening on http://127.0.0.1:9000, starting function bin/function.exe (cold start)
init() runs once: instance started
START RequestId: 3c24bc24-88c6-85e6-aba4-738a936041d1
request id 3c24bc24-88c6-85e6-aba4-738a936041d1
order A1 received
END RequestId: 3c24bc24-88c6-85e6-aba4-738a936041d1
REPORT RequestId: 3c24bc24-88c6-85e6-aba4-738a936041d1 Duration: 0.52 ms
```

Nhấn `Ctrl+C` để dừng.

### `localrun` hoạt động thế nào

`lambda.Start()` không tự mở cổng nghe. Nó đọc biến môi trường `AWS_LAMBDA_RUNTIME_API` rồi **long-poll** qua HTTP:

```
curl ──POST /2015-03-31/functions/function/invocations──▶ localrun
function ──GET  /2018-06-01/runtime/invocation/next──────▶ localrun  (block đến khi có event)
function ──POST /2018-06-01/runtime/invocation/{id}/response (hoặc /error)──▶ localrun ──▶ trả cho curl
```

`localrun` khởi động function với `AWS_LAMBDA_RUNTIME_API=127.0.0.1:9000`, nên **code function giống hệt bản deploy lên AWS**.
Đường dẫn invoke trùng với AWS Lambda Runtime Interface Emulator (RIE).

Giới hạn: chỉ có 1 instance, không giới hạn bộ nhớ, không có Extensions API, không mô phỏng scale (slide 5).

## Deploy lên AWS (slide 12)

> Chưa chạy thử: máy demo không có AWS CLI hay tài khoản. Riêng bước build `bootstrap` linux/arm64 đã kiểm tra thành công.

```powershell
# 1. Build cho Linux, file phải tên bootstrap
$env:GOOS="linux"; $env:GOARCH="arm64"; $env:CGO_ENABLED="0"
go build -tags lambda.norpc -o bootstrap main.go
# 2. Zip (công cụ zip của AWS cho Windows)
go install github.com/aws/aws-lambda-go/cmd/build-lambda-zip@latest
~\Go\Bin\build-lambda-zip.exe -o myFunction.zip bootstrap
# 3. Tạo function (GOARCH và --architectures phải khớp)
aws lambda create-function --function-name myFunction `
  --runtime provided.al2023 --handler bootstrap `
  --architectures arm64 --role <ROLE_ARN> `
  --zip-file fileb://myFunction.zip
# Gọi thử
aws lambda invoke --function-name myFunction --cli-binary-format raw-in-base64-out `
  --payload file://events/order.json out.json
```

Tham khảo: docs.aws.amazon.com/lambda/latest/dg/lambda-golang.html, golang-package.html, runtimes-api.html
