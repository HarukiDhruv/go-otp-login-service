package otp

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"time"

	redisdb "go-user-auth-api/pkg/redis"
)

// GenerateOTP creates a random 6-digit numeric string
func GenerateOTP() (string, error) {

	table := [...]byte{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}

	b := make([]byte, 6)

	n, err := io.ReadAtLeast(rand.Reader, b, 6)
	if n != 6 || err != nil {
		return "", err
	}

	for i := 0; i < len(b); i++ {
		b[i] = table[int(b[i])%len(table)]
	}

	return string(b), nil
}

// SaveOTP stores the OTP in Redis with expiration
func SaveOTP(email string, otp string) error {

	key := fmt.Sprintf("otp:%s", email)

	return redisdb.Client.Set(
		context.Background(),
		key,
		otp,
		5*time.Minute,
	).Err()
}

// GetOTP retrieves OTP from Redis
func GetOTP(email string) (string, error) {

	key := fmt.Sprintf("otp:%s", email)

	return redisdb.Client.Get(
		context.Background(),
		key,
	).Result()
}
