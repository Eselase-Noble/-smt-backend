package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS handles cross-origin requests. It allows credentialed requests from any
// origin in the allowedOrigins slice and responds to preflight OPTIONS with 200.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[strings.TrimSpace(o)] = struct{}{}
	}

	const headers = "Origin, Content-Type, Authorization, Accept, X-Requested-With"
	const methods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		if origin == "" {
			c.Next()
			return
		}

		_, ok := allowed[origin]
		if !ok {
			// Unknown origin — strip CORS headers and let the request fail
			// naturally in the browser (don't abort; non-browser clients still work).
			c.Next()
			return
		}

		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Vary", "Origin")

		if c.Request.Method == http.MethodOptions {
			c.Header("Access-Control-Allow-Methods", methods)
			c.Header("Access-Control-Allow-Headers", headers)
			c.Header("Access-Control-Max-Age", "86400")
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Next()
	}
}
