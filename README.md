# htmx + Go Template

Minimal AppThrust template for htmx + Go.

## Local development

```bash
go run .
```

## Docker

```bash
docker build -t htmx-go .
docker run --rm -p 8080:8080 htmx-go
```

Health check:

```bash
curl http://localhost:8080/healthz
```
