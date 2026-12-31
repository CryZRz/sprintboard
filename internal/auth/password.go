package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strings"

	"golang.org/x/crypto/argon2"
)

var ErrInvalidPasswordHas = errors.New("formato de hash invalido")
var ErrInvalidPasswordMismatch = errors.New("password incorrecto")

type argon2Params struct {
	memory      uint32 //64mb recoemndados como minimo
	iterations  uint32 //numero de pasadas sobre la memoria
	parallelims uint8
	saltLength  uint32 //logintud de salt en bytes
	keylenght   uint32
}

var defaultArgon2Params = argon2Params{
	memory:      64 * 1024,
	iterations:  3,
	parallelims: 2,
	saltLength:  16, //bytes
	keylenght:   32, //bytes
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, defaultArgon2Params.saltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generando salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		defaultArgon2Params.iterations,
		defaultArgon2Params.memory,
		defaultArgon2Params.parallelims,
		defaultArgon2Params.keylenght,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		defaultArgon2Params.memory,
		defaultArgon2Params.iterations,
		defaultArgon2Params.parallelims,
		b64Salt,
		b64Hash,
	)

	return encoded, nil
}

func VerifyPassword(password, encodedHash string) error {
	params, salt, hash, err := parseHash(encodedHash)

	if err != nil {
		return fmt.Errorf("parseando hash: %w", err)
	}

	otherHash := argon2.IDKey(
		[]byte(password),
		salt,
		params.iterations,
		params.memory,
		params.parallelims,
		params.keylenght,
	)

	if subtle.ConstantTimeCompare(hash, otherHash) != 1 {
		return ErrInvalidPasswordMismatch
	}

	return nil
}

func parseHash(encodedHash string) (*argon2Params, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 {
		return nil, nil, nil, ErrInvalidPasswordHas
	}

	if parts[1] != "argon2id" {
		return nil, nil, nil, ErrInvalidPasswordHas
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return nil, nil, nil, ErrInvalidPasswordHas
	}

	if version != argon2.Version {
		return nil, nil, nil, ErrInvalidPasswordHas
	}

	params := &argon2Params{}
	if _, err := fmt.Sscanf(
		parts[3],
		"m=%d,t=%d,p=%d",
		&params.memory,
		&params.iterations,
		&params.parallelims,
	); err != nil {
		return nil, nil, nil, ErrInvalidPasswordHas
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])

	if err != nil {
		return nil, nil, nil, ErrInvalidPasswordHas
	}
	params.saltLength, err = intToUint32(len(salt), "saltLength")

	if err != nil {
		return nil, nil, nil, err
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, nil, ErrInvalidPasswordHas
	}
	params.keylenght, err = intToUint32(len(hash), "saltLength")

	if err != nil {
		return nil, nil, nil, err
	}

	return params, salt, hash, nil
}

func intToUint32(value int, field string) (uint32, error) {
	if value < 0 {
		return 0, fmt.Errorf("%s no puede ser negativo", field)
	}

	if uint64(value) > uint64(math.MaxUint32) {
		return 0, fmt.Errorf(
			"%s excede el máximo permitido para uint32: %d",
			field,
			value,
		)
	}

	return uint32(value), nil
}
