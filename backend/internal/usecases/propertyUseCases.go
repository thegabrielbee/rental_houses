package usecases

import (
	"errors"

	"github.com/thegabrielbee/rental_houses/internal/domain/blockchains"
	"github.com/thegabrielbee/rental_houses/internal/domain/properties"
	"github.com/thegabrielbee/rental_houses/internal/infrastructure"
	"github.com/thegabrielbee/rental_houses/internal/service"
)

var db, err = infrastructure.NewDatabaseConnection()

func RegisterPropertyUseCase(network string, property properties.RegisterPropertyDTO) error {
	if blockchains.SupportBlockchain(network) {
		return errors.New("unsupported blockchain")
	}

	propertyId, err := service.SavePropertyToDatabase(db, property)
	if err != nil {
		return err
	}
	tx, err := service.CreatePropertyNFT(network, property)
	if err != nil {
		return err
	}
	err = service.SetNFTTXAndTransactionStatus(db, tx, blockchains.PENDING, propertyId)
	if err != nil {
		return err
	}

	return nil
}
