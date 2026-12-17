# go-payments-api

Small payments API in Go (Gin) used as an intentionally vulnerable demo application.

Do not deploy this code. It contains insecure code and outdated dependencies on purpose.

## Run

```
go build ./...
./go-payments-api
```

## Endpoints

- POST /login
- GET /payments?sort=
- GET /payments/search?customer=
- POST /payments/import (YAML)
- GET /receipts?file=
- GET /report?month=
- GET /webhook/test?url=
- GET /redirect?next=
- GET /greet?name=&lang=
