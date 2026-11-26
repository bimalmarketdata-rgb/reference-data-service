
package model
import "time"

type CryptoAsset struct {
    ID               string    `json:"id"`
    Rank             string    `json:"rank"`
    Symbol           string    `json:"symbol"`
    Name             string    `json:"name"`

    Supply           string    `json:"supply"`
    MaxSupply        string    `json:"maxSupply"`
    MarketCapUSD     string    `json:"marketCapUsd"`

    VolumeUsd24H     string    `json:"volumeUsd24Hr"`
    Explorer         string    `json:"explorer"`

    RefreshTimestamp time.Time
}
