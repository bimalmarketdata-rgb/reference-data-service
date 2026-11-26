package repository

import (
	"context"
	"fmt"
	
	"github.com/ClickHouse/clickhouse-go/v2"

     	"reference-data-service/configs"
)

func NewClickHouseConnection(
	cfg *configs.Config,
	) (clickhouse.Conn, error) {
	addr:=fmt.Sprintf(
	"%s:%d",
	cfg.ClickHouseHost,
	cfg.ClickHousePort,
)

conn,err:=clickhouse.Open(
	&clickhouse.Options{
	Addr: []string{addr},
	Auth: clickhouse.Auth{
	Database: cfg.ClickHouseDataBase,
	Username: cfg.ClickHouseUsername,
	Password: cfg.ClickHousePassword,
	},
	},
	)
if err!=nil{
	return nil,err
}
ctx := context.Background()

if err:=conn.Ping(ctx); err!=nil{
	return nil,err
}
return conn,nil
}
