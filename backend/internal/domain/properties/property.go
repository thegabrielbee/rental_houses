package properties

const (
	House     = "house"
	Apartment = "apartment"
)

type RegisterPropertyDTO struct {
	Id            int64   `json:"id"`
	BlockchainId  int     `json:"blockchainId"`
	Title         string  `json:"title" binding:"required"`
	PricePerMonth float32 `json:"pricePerMonth" binding:"required"`
	BedroomQty    int64   `json:"bedroomQty" binding:"required"`
	SquareMeters  int64   `json:"squareMeters" binding:"required"`
	Type          string  `json:"type" binding:"required"`
}

type RegisterRent struct {
	PropertyId         string `json:"propertyId" binding:"required"`
	AvailableStartDate string `json:"availableStartDate" binding:"required"` // TODO: Add date format validation
}
