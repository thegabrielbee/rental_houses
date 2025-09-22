package blockchains

import (
	"slices"

	"github.com/thegabrielbee/rental_houses/internal/domain/properties"
)

const (
	POLYGON string = "polygon"
)

var SUPPORTED_BLOCKCHAINS = []string{POLYGON}

const (
	PENDING TransactionStatus = "PENDING"
)

type TX string
type TransactionStatus string
type TransactionOptions string

func SupportBlockchain(network string) bool {
	return !slices.Contains(SUPPORTED_BLOCKCHAINS, network)
}

type IRentalProperties interface {
	RegisterProperty(property properties.RegisterPropertyDTO) (TX, error)
}
