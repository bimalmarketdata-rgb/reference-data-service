package configs

import (
	"fmt"
	"os"
	"strconv"
	
	"github.com/joho/godotenv"
)

type Config struct{
	CoinCapAPIKey string
	ClickHouseHost string
	ClickHousePort int
	ClickHouseDataBase string
	ClickHouseUsername string 
	ClickHousePassword string

	RefreshIntervalMinutes int
}


func Load() (*Config,error) {
	if err:=godotenv.Load("configs/.env");err!=nil{
		return nil,fmt.Errorf(
			"failed to load .env file :%w",err,
		)
	}

 clickHousePort,err :=strconv.Atoi(
	os.Getenv("CLICKHOUSE_PORT"),
)
if err != nil{
	return nil,fmt.Errorf(
		"invalid CLICKHOUSE_PORT:%w",
		err,
	)
    
}
refreshIntervalMinutes,err:=strconv.Atoi(
	os.Getenv("REFRESH_INTERVAL_MINUTES"),
)
if err != nil {
		return nil, fmt.Errorf(
			"invalid REFRESH_INTERVAL_MINUTES: %w",
			err,
		)
	}
cfg := &Config{
		CoinCapAPIKey: os.Getenv("COINCAP_API_KEY"),

		ClickHouseHost:     os.Getenv("CLICKHOUSE_HOST"),
		ClickHousePort:     clickHousePort,
		ClickHouseDataBase: os.Getenv("CLICKHOUSE_DATABASE"),
		ClickHouseUsername: os.Getenv("CLICKHOUSE_DATABASE_USERNAME"),
		ClickHousePassword: os.Getenv("CLICKHOUSE_PASSWORD"),

		RefreshIntervalMinutes: refreshIntervalMinutes,
	}

	if err != nil {
		return nil, err
	}

	return cfg, nil
}

