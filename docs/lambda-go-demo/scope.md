# Scope — lambda-go-demo

- Nguồn: `../AWS_Lambda_Go_Serverless_EN.pptx` (13 slide, Nguyen Chi Bao, ITCSIU24008).
- Yêu cầu của người dùng: làm một dự án nhỏ chạy demo, đi theo cấu trúc slide.
- Thư mục đích: `thuyettrinh/lambda-go-demo/`.
- Trong phạm vi: handler Go (slide 8–11), bảng ánh xạ slide sang code, chạy local không cần AWS, hướng dẫn deploy (slide 12).
- Ngoài phạm vi: deploy thật lên AWS (không có AWS CLI/tài khoản), mô phỏng scale nhiều instance (slide 5), dùng S3/aws-sdk-go-v2 (slide 10 chỉ minh họa ý tưởng init bằng một biến thời gian).
- Đã làm tuần tự trong một agent; không có review độc lập bởi agent khác.

# Verification (2026-12-10, Windows 11, Go 1.27.1, aws-lambda-go v1.55.1)

| Kiểm tra | Lệnh | Kết quả |
|---|---|---|
| vet | `go vet ./...` | PASS |
| Unit test | `go test -v ./...` | PASS (3/3) |
| E2E đơn hợp lệ | `curl -d @events/order.json …/invocations` | PASS: 200, receipt A1 |
| E2E đơn lỗi | `curl -i -d @events/bad-order.json …` | PASS: 200 + `X-Amz-Function-Error: Unhandled` + errorMessage |
| init chạy 1 lần | 3 request liên tiếp | PASS: log `init()` 1 lần, `instance_started_at` giống nhau |
| 5 request song song | 5 `curl &` | PASS: 5/5 đều có response, xếp hàng trên 1 instance |
| Build bootstrap linux/arm64 | `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc` | PASS: ELF ARM aarch64, statically linked |
| Deploy/invoke trên AWS | — | NOT RUN: không có AWS CLI/tài khoản |
| `go test -race` | — | NOT RUN: cần CGO/gcc trên Windows |
| Dọn process | `tasklist` | PASS: không còn process localrun/function |
