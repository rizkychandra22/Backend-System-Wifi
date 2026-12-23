package config

import (
	"fmt"
	"os"
	"strings"
)

const minJWTSecretBytes = 32

// JWTSecret returns the configured signing secret after validating its strength.
func JWTSecret() ([]byte, error) {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len([]byte(secret)) < minJWTSecretBytes {
		return nil, fmt.Errorf("JWT_SECRET harus dikonfigurasi dengan panjang minimal %d byte", minJWTSecretBytes)
	}

	return []byte(secret), nil
}
