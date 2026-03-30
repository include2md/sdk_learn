# sdk_learn

## Run dependencies

```bash
docker compose -f deploy/docker-compose.yml up -d
export MONGO_URI=mongodb://127.0.0.1:27017
```

## Run tests

```bash
go test ./...
go test ./tests/integration -run TestInboxE2E -v
```
