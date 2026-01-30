package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

var (
	ErrInvalidKey     = errors.New("encryption key must be 32 bytes (AES-256)")
	ErrDecryption     = errors.New("decryption failed - invalid ciphertext or key")
	ErrEmptyPlaintext = errors.New("plaintext cannot be empty")
)

// Encryptor предоставляет методы для шифрования и дешифрования строк
type Encryptor interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}

// AESGCMEncryptor реализация Encryptor с использованием AES-GCM
type AESGCMEncryptor struct {
	key []byte
}

// NewAESGCMEncryptor создает новый encryptor с заданным ключом
// Ключ должен быть 32 байта для AES-256
func NewAESGCMEncryptor(key []byte) (*AESGCMEncryptor, error) {
	if len(key) != 32 {
		return nil, ErrInvalidKey
	}
	return &AESGCMEncryptor{key: key}, nil
}

// NewAESGCMEncryptorFromString создает encryptor из base64 или raw строки
func NewAESGCMEncryptorFromString(keyStr string) (*AESGCMEncryptor, error) {
	// Пробуем декодить как base64
	if key, err := base64.StdEncoding.DecodeString(keyStr); err == nil && len(key) == 32 {
		return NewAESGCMEncryptor(key)
	}

	// Если не base64, используем как сырую строку
	key := []byte(keyStr)
	if len(key) < 32 {
		// Дополняем до 32 байт
		padded := make([]byte, 32)
		copy(padded, key)
		for i := len(key); i < 32; i++ {
			padded[i] = byte(i) // Простое дополнение
		}
		key = padded
	} else if len(key) > 32 {
		key = key[:32] // Обрезаем до 32 байт
	}

	return NewAESGCMEncryptor(key)
}

// Encrypt шифрует строку и возвращает base64 представление
func (e *AESGCMEncryptor) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", ErrEmptyPlaintext
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}

	// Генерируем случайный nonce (12 байт для GCM)
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	// Шифруем: nonce + ciphertext
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)

	// Возвращаем в base64 для удобного хранения
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt расшифровывает строку из base64 представления
func (e *AESGCMEncryptor) Decrypt(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", errors.New("ciphertext cannot be empty")
	}

	// Декодируем из base64
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}

	// Разделяем nonce и зашифрованные данные
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", ErrDecryption
	}

	nonce, encrypted := data[:nonceSize], data[nonceSize:]

	// Расшифровываем
	plaintext, err := gcm.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return "", ErrDecryption
	}

	return string(plaintext), nil
}

// MustEncrypt шифрует строку, паникует при ошибке (только для тестов)
func (e *AESGCMEncryptor) MustEncrypt(plaintext string) string {
	encrypted, err := e.Encrypt(plaintext)
	if err != nil {
		panic(fmt.Sprintf("encryption failed: %v", err))
	}
	return encrypted
}

// TestEncryptor создает encryptor для тестов со случайным ключом
func TestEncryptor() *AESGCMEncryptor {
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	enc, _ := NewAESGCMEncryptor(key)
	return enc
}
