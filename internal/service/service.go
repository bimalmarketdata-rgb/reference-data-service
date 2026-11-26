package service

import (
	coincap "reference-data-service/internal/client"
	"reference-data-service/internal/repository"
)

type ReferenceDataService struct {
	client *coincap.Client
	repository *repository.AssetRepository
}

func NewReferenceDataService(
	client *coincap.Client,
	repository *repository.AssetRepository,
) *ReferenceDataService {
	return &ReferenceDataService{
	client: client,
	repository: repository,
	}
	}

func (s *ReferenceDataService) RefreshAssets() error {
	assets,err :=s.client.GetAssets()
if err!=nil{
	return err
}

return s.repository.SaveAssets(assets)
}
