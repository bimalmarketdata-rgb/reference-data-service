package main

import (
	"log"

	coincap "reference-data-service/internal/client"
	"reference-data-service/internal/repository"
	"reference-data-service/internal/service"

	"reference-data-service/configs"
)

func main() {

	cfg, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := repository.NewClickHouseConnection(cfg)
	if err != nil {
		log.Fatal(err)
	}

	assetRepository := repository.NewAssetRepository(
		conn,
	)

	client := coincap.NewClient(
		cfg.CoinCapAPIKey,
	)

	referenceDataService := service.NewReferenceDataService(
		client,
		assetRepository,
	)

	if err := referenceDataService.RefreshAssets(); err != nil {
		log.Fatal(err)
	}

	log.Println("Asset refresh completed successfully")
}
