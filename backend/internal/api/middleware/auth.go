 package middleware
 
 import (
 	"net/http"
 	"strings"
 
 	"github.com/gin-gonic/gin"
 	"github.com/golang-jwt/jwt/v5"
 )
 
 var jwtSecret []byte
 
 func InitJWTSecret(secret string) {
 	jwtSecret = []byte(secret)
 }
 
 func AuthRequired() gin.HandlerFunc {
 	return func(c *gin.Context) {
 		authHeader := c.GetHeader("Authorization")
 		if authHeader == "" {
 			c.JSON(http.StatusUnauthorized, gin.H{"code": 1002, "message": "missing authorization header"})
 			c.Abort()
 			return
 		}
 		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
 		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
 			return jwtSecret, nil
 		})
 		if err != nil || !token.Valid {
 			c.JSON(http.StatusUnauthorized, gin.H{"code": 1002, "message": "invalid or expired token"})
 			c.Abort()
 			return
 		}
 		claims, ok := token.Claims.(jwt.MapClaims)
 		if !ok {
 			c.JSON(http.StatusUnauthorized, gin.H{"code": 1002, "message": "invalid token claims"})
 			c.Abort()
 			return
 		}
 		c.Set("user_id", int64(claims["user_id"].(float64)))
 		c.Set("role_id", int64(claims["role_id"].(float64)))
 		c.Set("username", claims["username"].(string))
 		c.Next()
 	}
 }
 
 func AdminRequired() gin.HandlerFunc {
 	return func(c *gin.Context) {
 		roleID, _ := c.Get("role_id")
 		if roleID != int64(1) {
 			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "admin role required"})
 			c.Abort()
 			return
 		}
 		c.Next()
 	}
 }
 
 func ManagerOrAdmin() gin.HandlerFunc {
 	return func(c *gin.Context) {
 		roleID, _ := c.Get("role_id")
 		rid := roleID.(int64)
 		if rid != 1 && rid != 2 {
 			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "manager or admin role required"})
 			c.Abort()
 			return
 		}
 		c.Next()
 	}
 }
