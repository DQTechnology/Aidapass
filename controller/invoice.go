package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	invalidParamsMessage   = "参数错误"
	invoiceNotFoundMessage = "发票不存在"
)

func GetUserInvoices(c *gin.Context) {
	userID := c.GetInt("id")
	pageInfo := common.GetPageQuery(c)

	rows, total, err := model.ListUserInvoiceRows(userID, *pageInfo)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(rows)
	common.ApiSuccess(c, pageInfo)
}

func CreateInvoice(c *gin.Context) {
	userID := c.GetInt("id")
	var req model.InvoiceCreateRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": invalidParamsMessage,
		})
		return
	}

	invoice, err := model.CreateInvoiceForTopUp(userID, req)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}

	common.ApiSuccess(c, invoice)
}

func GetUserInvoice(c *gin.Context) {
	userID := c.GetInt("id")
	invoiceID, err := strconv.Atoi(c.Param("id"))
	if err != nil || invoiceID <= 0 {
		common.ApiErrorMsg(c, invoiceNotFoundMessage)
		return
	}

	invoice, err := model.GetUserInvoiceByID(userID, invoiceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			common.ApiErrorMsg(c, invoiceNotFoundMessage)
			return
		}
		common.ApiError(c, err)
		return
	}

	common.ApiSuccess(c, invoice)
}
