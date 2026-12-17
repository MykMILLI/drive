package connect

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

func gcm(serverKey []byte) (cipher.AEAD, error) {
	if len(serverKey) == 0 {
		return nil, errors.New("the server has no key to protect passwords with")
	}
	sum := sha256.Sum256(append([]byte("drive-connect-v1:"), serverKey...))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Seal encrypts a password so it can sit in a file.
func Seal(serverKey []byte, plain string) (string, error) {
	g, err := gcm(serverKey)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(plain), nil)), nil
}

// Open reverses Seal. It fails if the server key changed.
func Open(serverKey []byte, sealed string) (string, error) {
	g, err := gcm(serverKey)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil || len(raw) < g.NonceSize() {
		return "", errors.New("saved password unreadable")
	}
	out, err := g.Open(nil, raw[:g.NonceSize()], raw[g.NonceSize():], nil)
	if err != nil {
		return "", errors.New("saved password unreadable")
	}
	return string(out), nil
}
