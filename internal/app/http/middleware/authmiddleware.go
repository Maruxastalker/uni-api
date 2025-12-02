package bookinghttpmiddleware

import (
	bookingconfig "booking-service/internal/config"
	bookingutils "booking-service/utils"
	"context"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"time"
)

type HTTPAuthMiddleware struct {
	cfg        *bookingconfig.Config
	tokenUtils *bookingutils.TokenUtils
}

func NewHTTPAuthMiddleware(cfg *bookingconfig.Config, tokenUtils *bookingutils.TokenUtils) *HTTPAuthMiddleware {
	return &HTTPAuthMiddleware{
		cfg:        cfg,
		tokenUtils: tokenUtils,
	}
}
func (md HTTPAuthMiddleware) JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read access token from cookie
		accessTokenCookie, err := r.Cookie("access_token")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		accessToken := accessTokenCookie.Value

		claims, err := md.tokenUtils.GetClaimsFromToken(accessToken)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Проверка срока действия токена
		if exp, ok := claims["exp"].(float64); ok {
			if time.Unix(int64(exp), 0).Before(time.Now()) {
				http.Error(w, "Token expired", http.StatusUnauthorized)
				return
			}
		}

		userGuidStr, ok := claims["user_guid"].(string)
		if !ok {
			http.Error(w, "user_guid not found in token", http.StatusUnauthorized)
			return
		}

		userGuid, err  := uuid.Parse(userGuidStr)

		// Кладем user_id в контекст
		ctx := context.WithValue(r.Context(), "user_guid", userGuid)

		// Всё ок, вызываем следующий хендлер
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
