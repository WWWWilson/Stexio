The project is divided into two parts, one is API and the other is scheduled task

API
go run ./cmd/api/main.go //提供 REST API

pool task

    go run ./cmd/indexer/main.go //持续监听链上数据，并同步数据库
