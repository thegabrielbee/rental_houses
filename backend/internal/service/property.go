package service

import (
	"errors"
	"fmt"

	"github.com/thegabrielbee/rental_houses/internal/domain/blockchains"
	"github.com/thegabrielbee/rental_houses/internal/domain/blockchains/polygon"
	"github.com/thegabrielbee/rental_houses/internal/domain/properties"
	"github.com/thegabrielbee/rental_houses/internal/infrastructure"
)

func SavePropertyToDatabase(db infrastructure.DBConnection, property properties.RegisterPropertyDTO) (int, error) {
	query := "INSERT INTO PROPERTY (TITLE, PRICE, BEDROOM_QTY, SQUARE_METERS, TYPE) VALUES ($1, $2, $3, $4, $5) RETURNING ID"
	var id int
	err := db.QueryRow(query, id, property.Title, property.PricePerMonth, property.BedroomQty, property.SquareMeters, property.Type)
	if err != nil {
		return -1, err
	}
	return id, nil
}

func getNetWorkImplementation(network string) (blockchains.IRentalProperties, error) {
	switch network {
	case blockchains.POLYGON:
		return polygon.NewPolygonImpl()
	default:
		return nil, fmt.Errorf("no impl found for %s", network)
	}
}

func CreatePropertyNFT(network string, property properties.RegisterPropertyDTO) (blockchains.TX, error) {
	if blockchains.SupportBlockchain(network) {
		return "", errors.New("unsupported blockchain")
	}

	impl, err := getNetWorkImplementation(network)
	if err != nil {
		return "", err
	}
	return impl.RegisterProperty(property)
}

func SetNFTTXAndTransactionStatus(db infrastructure.DBConnection, tx blockchains.TX, status blockchains.TransactionStatus, propertyId int) error {
	query := "UPDATE PROPERTY SET TX = $1, BLOCKCHAIN_TRANSACTION_STATUS = $2 WHERE ID = $3"
	_, err := db.Query(query, tx, status, propertyId)
	return err
}
