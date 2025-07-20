package helpers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"
)

func ExtractUserIDFromToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	fmt.Println("Metadata:", md)
	if !ok {
		return "", errors.New("no metadata in context")
	}

	authHeaders := md["authorization"]
	if len(authHeaders) == 0 {
		return "", errors.New("no authorization token in metadata")
	}

	rawToken := authHeaders[0]
	const prefix = "Bearer "
	if !strings.HasPrefix(rawToken, prefix) {
		return "", fmt.Errorf("invalid token format (expected prefix 'Bearer '): %s", rawToken)
	}

	tokenStr := strings.TrimPrefix(rawToken, prefix)

	// Debug print
	fmt.Println("🔑 Raw JWT token string:", tokenStr)

	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		return "", errors.New("JWT_SECRET not set in environment")
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		// Optional: check signing method
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		fmt.Println("❌ Token parse error:", err)
		return "", errors.New("invalid JWT")
	}
	if !token.Valid {
		return "", errors.New("token is not valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("token claims are not of type MapClaims")
	}

	// Debug print
	fmt.Println("📦 JWT Claims:", claims)

	userID, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("sub (user_id) not found or not a string in token")
	}

	fmt.Println("✅ Authenticated user:", userID)
	return userID, nil
}
