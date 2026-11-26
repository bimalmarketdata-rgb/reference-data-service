package coincap

import (
	"encoding/json"
	"fmt"
	"net/http"
	
	"reference-data-service/internal/model"
)

type AssetResponse struct {
	Data []model.CryptoAsset `json:"data"`
}

type Client struct {
	apiKey string
	baseURL string
}

func NewClient(apiKey string)*Client{
	return &Client{
	apiKey: apiKey,
	baseURL: "https://rest.coincap.io/v3",
	}
}

func (c *Client) GetAssets()([]model.CryptoAsset,error){
	var allAssets []model.CryptoAsset

	limit :=2500
	offset:=0
for{
	url:=fmt.Sprintf("%s/assets?limit=%d&offset=%d&apiKey=%s",
		c.baseURL,
		limit,
		offset,
		c.apiKey,
)
	resp,err:=http.Get(url)
	if err!=nil {
	return nil,err
	}


var response AssetResponse
if err :=json.NewDecoder(resp.Body).
	Decode(&response);err!=nil{
	resp.Body.Close()
	return nil,err
	}
resp.Body.Close()

if len(response.Data)==0{
	break
}

allAssets =append(
	allAssets,
	response.Data...,
)
fmt.Printf(
	"Loaded %d assets so far \n",
	len(allAssets),
)
	offset+=limit
}
return allAssets,nil
}

