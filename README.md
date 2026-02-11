# testgitpush

## Setup
1. Install Go `1.22+`.
2. (Optional) copy env defaults:
   ```bash
   cp .env.example .env
   ```
3. Ensure `HTTP_ADDR` is set (default is `:8080`).

## Run Locally
```bash
make run
```

The service starts on `http://localhost:8080` by default.

## Validate Hello Endpoint
```bash
curl -i http://localhost:8080/api/v1/hello
```

Expected result:
- HTTP status: `200 OK`
- Header includes: `Content-Type: application/json`
- Body:
  ```json
  {"message":"hello, world"}
  ```
