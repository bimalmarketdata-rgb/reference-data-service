package repository

import (
	"context"
	"github.com/ClickHouse/clickhouse-go/v2"
        "time"
	"reference-data-service/internal/model"
	
)

type AssetRepository struct{
	conn clickhouse.Conn
}
func NewAssetRepository(
	conn clickhouse.Conn,
) *AssetRepository{
	return &AssetRepository{
	conn:conn,
	}
}

func(r *AssetRepository) SaveAssets(
	assets []model.CryptoAsset,
) error{
	ctx :=context.Background()

	batch,err :=r.conn.PrepareBatch(
		ctx,
		`
                 INSERT INTO metadata.crypto_assets
		(
			id,
            		rank,
            		symbol,
            		name,
            		supply,
            		max_supply,
			market_cap_usd,
            		volume_usd_24h,
            		explorer,
            		refresh_timestamp
        )
		)
      		`,
		)
	if err!=nil{
	return err
}
	for _,asset := range assets {
		err := batch.Append(
		asset.ID,
    		asset.Rank,
    		asset.Symbol,
    		asset.Name,
    		asset.Supply,
    		asset.MaxSupply,
		asset.MarketCapUSD,
    		asset.VolumeUsd24H,
    		asset.Explorer,
    		time.Now(),
	)
if err!=nil{
	return err
	}
}
return batch.Send()
}
