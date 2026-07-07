 package response
 
 import (
 	"net/http"
 
 	"github.com/gin-gonic/gin"
 )
 
 type Response struct {
 	Code    int         `json:"code"`
 	Message string      `json:"message"`
 	Data    interface{} `json:"data"`
 }
 
 type PaginatedResponse struct {
 	Code    int         `json:"code"`
 	Message string      `json:"message"`
 	Data    interface{} `json:"data"`
 	Meta    Meta        `json:"meta"`
 }
 
 type Meta struct {
 	Total    int `json:"total"`
 	Page     int `json:"page"`
 	PageSize int `json:"page_size"`
 }
 
 func Success(c *gin.Context, data interface{}) {
 	c.JSON(http.StatusOK, Response{Code: 0, Message: "success", Data: data})
 }
 
 func SuccessPaginated(c *gin.Context, data interface{}, total, page, pageSize int) {
 	c.JSON(http.StatusOK, PaginatedResponse{
 		Code: 0, Message: "success", Data: data,
 		Meta: Meta{Total: total, Page: page, PageSize: pageSize},
 	})
 }
 
 func Error(c *gin.Context, httpStatus, code int, message string) {
 	c.JSON(httpStatus, Response{Code: code, Message: message, Data: nil})
 }
 
 func BadRequest(c *gin.Context, message string) {
 	Error(c, http.StatusBadRequest, 1001, message)
 }
 
 func Unauthorized(c *gin.Context, message string) {
 	Error(c, http.StatusUnauthorized, 1002, message)
 }
 
 func Forbidden(c *gin.Context, message string) {
 	Error(c, http.StatusForbidden, 1003, message)
 }
 
 func NotFound(c *gin.Context, message string) {
 	Error(c, http.StatusNotFound, 1004, message)
 }
 
 func ServerError(c *gin.Context, message string) {
 	Error(c, http.StatusInternalServerError, 1005, message)
 }
