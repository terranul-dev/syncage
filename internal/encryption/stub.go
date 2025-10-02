package encryption

import (
	"context"
	"errors"
	"net/http"
)

var errNotImplemented = errors.New("encryption: not implemented")

type VaultConfig struct {
	Address    string
	Token      string
	MountPath  string
	Namespace  string
	HTTPClient *http.Client
}

type GenerateDataKeyInput struct {
	KeyName string
}

type DataKey struct {
	Ciphertext string
	Version    int
	KeyID      string
}

type VaultClient struct{}

func NewVaultClient(VaultConfig) (*VaultClient, error) {
	return nil, errNotImplemented
}

func (v *VaultClient) GenerateDataKey(context.Context, GenerateDataKeyInput) (DataKey, error) {
	return DataKey{}, errNotImplemented
}
