package polygon

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/thegabrielbee/rental_houses/internal/domain/blockchains"
	"github.com/thegabrielbee/rental_houses/internal/domain/properties"
)

type PolygonImpl struct {
	client     *ethclient.Client
	NetworkRPC string
}

func NewPolygonImpl() (*PolygonImpl, error) {
	networkRPC, err := getNetworkRPC()
	if err == nil {
		return nil, err
	}

	client, err := ethclient.Dial(networkRPC)
	if err != nil {
		return nil, fmt.Errorf("failed client: %v", err)
	}
	return &PolygonImpl{
		client:     client,
		NetworkRPC: networkRPC,
	}, nil
}

func (p PolygonImpl) RegisterProperty(property properties.RegisterPropertyDTO) (blockchains.TX, error) {
	auth, err := getAuth(p.NetworkRPC, p.client)
	if err != nil {
		return "", fmt.Errorf("error setting transaction config: %v", err)
	}

	contract, err := p.getContractInstance(blockchains.POLYGON, p.client)
	if err != nil {
		return "", fmt.Errorf("error conecting to contract: %v", err)
	}

	tx, err := contract.RegisterProperty(auth, PropertyFromDomainToPolygon(property))
	if err != nil {
		return "", fmt.Errorf("failing submitting transaction: %v", err)
	}

	return blockchains.TX(tx.Hash().String()), nil
}

func (p PolygonImpl) getContractInstance(network string, client *ethclient.Client) (*Main, error) {
	tokenContractAddress := getNetworkContract()
	if tokenContractAddress.Hex() == "" {
		return nil, fmt.Errorf("undefined contract for network '%s'", network)
	}

	instance, err := NewMain(tokenContractAddress, client)
	if err != nil {
		return nil, fmt.Errorf("error instantianting contract: %v", err)
	}

	return instance, nil
}

func PropertyFromDomainToPolygon(r properties.RegisterPropertyDTO) RentalPropertiesProperty {
	mult := math.Pow(10, 2)

	return RentalPropertiesProperty{
		Id:            big.NewInt(r.Id),
		Title:         r.Title,
		PricePerMonth: big.NewInt(int64(float64(r.PricePerMonth) * mult)),
		BedroomQty:    big.NewInt(r.BedroomQty),
		SquareMeters:  big.NewInt(r.SquareMeters),
		PropertyType:  r.Type,
	}
}

func getNetworkPrivateKey() string {
	return fmt.Sprintf("%s_PRIVATE_KEY", blockchains.POLYGON)
}

func getNetworkContract() common.Address {
	return common.HexToAddress(fmt.Sprintf("%s_RENTAL_CONTRACT", blockchains.POLYGON))
}

func getNetworkRPC() (string, error) {
	networkRPC := fmt.Sprintf("%s_RPC", blockchains.POLYGON)
	if networkRPC == "" {
		return "", fmt.Errorf("undefined RPC for network '%s'", blockchains.POLYGON)
	}
	return networkRPC, nil
}

func getAuth(networkRPC string, client *ethclient.Client) (*bind.TransactOpts, error) {
	privateKeyHex := getNetworkPrivateKey()
	if privateKeyHex == "" {
		return nil, fmt.Errorf("undefined private key for network '%s'", blockchains.POLYGON)
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("error loading privateKey: %v", err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("error converting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return nil, fmt.Errorf("error getting nonce: %v", err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("error getting gasfee: %v", err)
	}

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("error getting chain ID: %v", err)
	}

	// Criar um "transactor" autenticado para assinar a transação
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("error creationg transactor: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(300000)
	auth.GasPrice = gasPrice
	return auth, nil
}
