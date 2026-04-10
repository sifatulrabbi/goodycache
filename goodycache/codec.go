package goodycache

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

const (
	EncryptionBase64 = "base64"
)

type Codec interface {
	Marshal(v any) (*string, error)
	Unmarshal(data string, out any) error
}

type CodecWithEncryption struct {
	encryptionType string
}

func NewDefaultCodec(encryptionType string) CodecWithEncryption {
	return CodecWithEncryption{encryptionType}
}

var _ Codec = NewDefaultCodec(EncryptionBase64) // Ensuring the implementation is correct

func (c CodecWithEncryption) Marshal(v any) (*string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, nil
	}

	var dataStr string
	switch c.encryptionType {
	case EncryptionBase64:
		dataStr = base64.StdEncoding.EncodeToString(raw)
	default:
		return nil, fmt.Errorf("invalid encryption %q selected for the codec", c.encryptionType)
	}

	return &dataStr, err
}

func (c CodecWithEncryption) Unmarshal(data string, out any) error {
	var (
		raw []byte
		err error
	)

	switch c.encryptionType {
	case EncryptionBase64:
		raw, err = base64.StdEncoding.DecodeString(data)
		if err != nil {
			fmt.Printf("Failed to decode the data with encryption %s. Error: %s\n",
				c.encryptionType, err)
			return err
		}
	default:
		return fmt.Errorf("invalid encryption %q selected for the codec", c.encryptionType)
	}

	if err = json.Unmarshal(raw, out); err != nil {
		fmt.Printf("Failed to unmarshal the stored data. Encryption: %s. Error: %s. \n",
			c.encryptionType, err)
		return err
	}

	return nil
}
