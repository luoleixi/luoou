package utils

import (
	"github.com/golang-jwt/jwt/v5"
	"luoou/infra-client/common/apperr"
)

type MyClaims struct {
	UID      string `json:"uid"`
	Username string `json:"username"`
	Role     string `json:"role"`

	jwt.RegisteredClaims
}

func ParseToken(tokenString string) (*MyClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte("luoleixi"), nil
	})

	if err != nil {
		return nil, apperr.Newf(apperr.ErrAuthUnauthorized, "认证失败")
	}

	if claims, ok := token.Claims.(*MyClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, apperr.Newf(apperr.ErrAuthUnauthorized, "认证失败")
}
