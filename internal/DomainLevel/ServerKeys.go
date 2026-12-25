package DomainLevel

import (
	"encoding/hex"
	"errors"
	"os"
)

type NewServerKeys struct {
	MasterKeyPublic  []byte
	WorkerPrivateKey []byte
}

var ServerKeys NewServerKeys

func (s NewServerKeys) GerOurPrivateKey() []byte {
	return s.WorkerPrivateKey
}

func SetCryptoKeys() error {
	if os.Getenv("Public_Key_Master_Server") == "" || os.Getenv("Our_Private_Key") == "" {
		return errors.New("keys weren't set up ")
	}
	masterKey := os.Getenv("Public_Key_Master_Server")
	ourKey := os.Getenv("Our_Private_Key")
	k1, err := hex.DecodeString(masterKey)
	if err != nil {
		return err
	}
	k2, err := hex.DecodeString(ourKey)
	if err != nil {
		return err
	}
	ServerKeys = NewServerKeys{
		MasterKeyPublic:  k1,
		WorkerPrivateKey: k2,
	}
	return nil
}

func (s NewServerKeys) GetMasterPublicKey() []byte {
	return s.MasterKeyPublic
}
