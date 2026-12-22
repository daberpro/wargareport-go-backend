package argon2hash

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Argon2HashConfig struct {
	Memory  uint32
	Time    uint32
	Threads uint8
	SaltLen uint32
	HashLen uint32
}

func NewArgon2HashConfig(memory uint32, time uint32, threads uint8, saltLen uint32, hashLen uint32) *Argon2HashConfig {
	return &Argon2HashConfig{
		Memory:  memory,
		Time:    time,
		Threads: threads,
		SaltLen: saltLen,
		HashLen: hashLen,
	}
}

func NewDefaultArgon2HashConfig() *Argon2HashConfig {
	return NewArgon2HashConfig(
		64*1024,
		3,
		4,
		16,
		32,
	)
}

func (a2hc *Argon2HashConfig) Hash(password string) string {
	salt := a2hc.genSalt()
	hash := argon2.IDKey([]byte(password), salt, a2hc.Time, a2hc.Memory, a2hc.Threads, a2hc.HashLen)

	base64Salt := base64.RawStdEncoding.EncodeToString(salt)
	base64Hash := base64.RawStdEncoding.EncodeToString(hash)

	args := []any{argon2.Version, a2hc.Memory, a2hc.Time, a2hc.Threads, base64Salt, base64Hash}
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", args...)

}

func (a2hc *Argon2HashConfig) Compare(hashed string, password string) error {
	rawConfig := strings.Split(hashed, "$")
	if len(rawConfig) != 6 {
		return errors.New("invalid hash format")
	}
	if rawConfig[1] != "argon2id" {
		return errors.New("wrong algorithm")
	}

	hashedVersion := 0
	_, err := fmt.Sscanf(rawConfig[2], "v=%d", &hashedVersion)
	if err != nil {
		return err
	}
	if argon2.Version != hashedVersion {
		return errors.New("Mismatch version")
	}

	var memory, time uint32
	var threads uint8
	_, err_conf := fmt.Sscanf(rawConfig[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err_conf != nil {
		return err_conf
	}

	salt, err := base64.RawStdEncoding.DecodeString(rawConfig[4])
	if err != nil {
		return err
	}

	hash, err := base64.RawStdEncoding.DecodeString(rawConfig[5])
	if err != nil {
		return err
	}

	newHashed := argon2.IDKey([]byte(password), salt, a2hc.Time, a2hc.Memory, a2hc.Threads, uint32(len(hash)))
	if subtle.ConstantTimeCompare(hash, newHashed) != 1 {
		return ErrUnrecognizedPassword
	}
	return nil
}

func (a2hc *Argon2HashConfig) genSalt() []byte {
	salt := make([]byte, a2hc.SaltLen)
	rand.Read(salt)
	return salt
}

var (
	ErrUnrecognizedPassword = errors.New("Unrecognized password")
)
