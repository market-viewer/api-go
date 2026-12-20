package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

type Cipher struct{ aead cipher.AEAD }

func New(key string) (*Cipher, error) {
	//transfer AES256 encryption key from base64 back to bytes
	k, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("decode encryption key: %w", err)
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead}, nil
}

func (c *Cipher) Encrypt(s string) string {
	return base64.StdEncoding.EncodeToString(c.aead.Seal(nil, nil, []byte(s), nil))
}

func (c *Cipher) Decrypt(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	plain, err := c.aead.Open(nil, nil, b, nil)
	return string(plain), err
}
