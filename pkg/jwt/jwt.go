// Package jwt
package jwt

import (
	"fmt"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/nujabuz/ochat/internal/entity"
)

type Interface interface {
	GenerateToken(userID int64) (string, error)
	ParseToken(tokenString string) (string, error)
}

type Manager struct {
	issuer   string
	secret   string
	duration int // seconds
}

func New(issuer string, secret string, duration int) Interface {
	return &Manager{
		issuer:   issuer,
		secret:   secret,
		duration: duration,
	}
}

func (m *Manager) GenerateToken(userID int64) (string, error) {
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.RegisteredClaims{
		Issuer:    m.issuer,
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwtlib.NewNumericDate(time.Now()),
		ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(time.Duration(m.duration) * time.Second)),
	})

	signedToken, err := token.SignedString([]byte(m.secret))
	if err != nil {
		return "", fmt.Errorf("%w: failed when signing token", entity.ErrInternalServer)
	}

	return signedToken, nil
}

func (m *Manager) ParseToken(tokenString string) (string, error) {
	token, err := jwtlib.Parse(tokenString, func(token *jwtlib.Token) (any, error) {
		return []byte(m.secret), nil
	},
		jwtlib.WithIssuer(m.issuer),
		jwtlib.WithExpirationRequired(),
		jwtlib.WithIssuedAt(),
		jwtlib.WithValidMethods([]string{"HS256"}),
	)
	if err != nil {
		return "", fmt.Errorf("%w: failed when parsing token", entity.ErrInvalidCredentials)
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return "", fmt.Errorf("%w: failed when parsing token", entity.ErrInvalidCredentials)
	}

	return sub, nil
}
