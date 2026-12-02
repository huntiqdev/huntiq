package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"
)

// OTPCrypto handles OTP encryption/decryption with injected key
type OTPCrypto struct {
	key []byte
}

// NewOTPCrypto creates a new OTP crypto instance with the provided base64-encoded key
func NewOTPCrypto(keywordBase64 string) (*OTPCrypto, error) {
	decoded, err := base64.StdEncoding.DecodeString(keywordBase64)
	if err != nil || len(decoded) < 32 {
		return nil, errors.New("OTP_ENCRYPT_KEY must be a base64-encoded string decoding to at least 32 bytes")
	}
	return &OTPCrypto{
		key: decoded[:32],
	}, nil
}

// EncryptOTP encrypts a 6-digit OTP code using AES-256-GCM.
// Returns a hex-encoded string: 24-byte nonce || ciphertext || 16-byte tag.
func (o *OTPCrypto) EncryptOTP(plainCode string) (string, error) {
	block, err := aes.NewCipher(o.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize()) // 12 bytes
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plainCode), nil)
	return hex.EncodeToString(ciphertext), nil
}

// DecryptOTP decrypts a hex-encoded AES-256-GCM ciphertext back to the 6-digit code.
func (o *OTPCrypto) DecryptOTP(hexCipher string) (string, error) {
	data, err := hex.DecodeString(hexCipher)
	if err != nil {
		return "", errors.New("invalid OTP ciphertext encoding")
	}
	block, err := aes.NewCipher(o.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("OTP decryption failed — tampered or wrong key")
	}
	return string(plain), nil
}

// HashOTP computes an HMAC-SHA256 digest bound to category, identifier, and purpose so raw OTPs are never persisted.
func (o *OTPCrypto) HashOTP(category, identifier, purpose, plainCode string) string {
	mac := hmac.New(sha256.New, o.key)
	mac.Write([]byte(strings.ToLower(strings.TrimSpace(category))))
	mac.Write([]byte("|"))
	mac.Write([]byte(strings.TrimSpace(identifier)))
	mac.Write([]byte("|"))
	mac.Write([]byte(strings.ToLower(strings.TrimSpace(purpose))))
	mac.Write([]byte("|"))
	mac.Write([]byte(strings.TrimSpace(plainCode)))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyOTPHash verifies a candidate OTP code against the stored HMAC digest using constant-time comparison.
func (o *OTPCrypto) VerifyOTPHash(category, identifier, purpose, candidateCode, expectedHash string) bool {
	if expectedHash == "" || candidateCode == "" {
		return false
	}
	actualHash := o.HashOTP(category, identifier, purpose, candidateCode)
	return subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) == 1
}

// HashIdentifier produces a deterministic keyed HMAC-SHA256 digest for identity numbers and provider phone indexing.
func (o *OTPCrypto) HashIdentifier(namespace, value string) string {
	mac := hmac.New(sha256.New, o.key)
	mac.Write([]byte(namespace))
	mac.Write([]byte(":"))
	mac.Write([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(mac.Sum(nil))
}

// RandomHexToken generates a cryptographically random hex string of nBytes*2 length.
func RandomHexToken(nBytes int) (string, error) {
	if nBytes <= 0 {
		nBytes = 16
	}
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
