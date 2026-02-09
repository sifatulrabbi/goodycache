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
	encryption string
}

func NewDefaultCodec(encryption string) CodecWithEncryption {
	return CodecWithEncryption{encryption}
}

// For ensuring the implementation is correct
var _ Codec = NewDefaultCodec(EncryptionBase64)

func (c CodecWithEncryption) Marshal(v any) (*string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, nil
	}

	var dataStr string
	switch c.encryption {
	case EncryptionBase64:
		dataStr = base64.StdEncoding.EncodeToString(raw)
	default:
		return nil, fmt.Errorf("invalid encryption %q selected for the codec", c.encryption)
	}
	return &dataStr, err
}

func (c CodecWithEncryption) Unmarshal(data string, out any) error {
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return err
	}

	switch c.encryption {
	case EncryptionBase64:
		if err = json.Unmarshal(raw, out); err != nil {
			return err
		}
	default:
		return fmt.Errorf("invalid encryption %q selected for the codec", c.encryption)
	}
	return nil
}
