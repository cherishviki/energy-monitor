 package handler
 
 import (
 	"strconv"
 
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type DeviceHandler struct {
 	svc *service.DeviceService
 }
 
 func NewDeviceHandler(svc *service.DeviceService) *DeviceHandler {
 	return &DeviceHandler{svc: svc}
 }
 
 func (h *DeviceHandler) List(c *gin.Context) {
 	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
 	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
 	devices, total, err := h.svc.List(page, pageSize)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.SuccessPaginated(c, devices, total, page, pageSize)
 }
 
 func (h *DeviceHandler) Get(c *gin.Context) {
 	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
 	device, err := h.svc.GetByID(id)
 	if err != nil {
 		response.NotFound(c, "device not found")
 		return
 	}
 	response.Success(c, device)
 }
 
 func (h *DeviceHandler) Create(c *gin.Context) {
 	var d model.Device
 	if err := c.ShouldBindJSON(&d); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	id, err := h.svc.Create(&d)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, gin.H{"id": id})
 }
 
 func (h *DeviceHandler) Update(c *gin.Context) {
 	var d model.Device
 	if err := c.ShouldBindJSON(&d); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	if err := h.svc.Update(&d); err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, nil)
 }
 
 func (h *DeviceHandler) Delete(c *gin.Context) {
 	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
 	if err := h.svc.Delete(id); err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, nil)
 }
