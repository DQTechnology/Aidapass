package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type invoiceAPIResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type invoicePageResponse struct {
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Total    int                     `json:"total"`
	Items    []model.InvoiceTopUpRow `json:"items"`
}

func setupInvoiceControllerTestDB(t *testing.T) {
	t.Helper()

	prevDB := model.DB
	prevUsingSQLite := common.UsingSQLite
	prevUsingMySQL := common.UsingMySQL
	prevUsingPostgreSQL := common.UsingPostgreSQL
	prevRedisEnabled := common.RedisEnabled

	gin.SetMode(gin.TestMode)
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.RedisEnabled = false

	dbName := strings.ReplaceAll(t.Name(), "/", "_")
	db, err := gorm.Open(sqlite.Open("file:"+dbName+"?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}, &model.Invoice{}))
	model.DB = db

	t.Cleanup(func() {
		model.DB = prevDB
		common.UsingSQLite = prevUsingSQLite
		common.UsingMySQL = prevUsingMySQL
		common.UsingPostgreSQL = prevUsingPostgreSQL
		common.RedisEnabled = prevRedisEnabled

		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})
}

func invoiceTestContext(t *testing.T, method string, target string, body any, userID int) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()

	requestBody := bytes.NewReader(nil)
	switch v := body.(type) {
	case nil:
	case string:
		requestBody = bytes.NewReader([]byte(v))
	case []byte:
		requestBody = bytes.NewReader(v)
	default:
		payload, err := common.Marshal(v)
		require.NoError(t, err)
		requestBody = bytes.NewReader(payload)
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(method, target, requestBody)
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set("id", userID)
	return ctx, recorder
}

func decodeInvoiceAPIResponse(t *testing.T, recorder *httptest.ResponseRecorder) invoiceAPIResponse {
	t.Helper()

	var response invoiceAPIResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	return response
}

func seedInvoiceControllerTopUp(t *testing.T, userID int, status string, tradeNo string) *model.TopUp {
	t.Helper()

	topUp := &model.TopUp{
		UserId:        userID,
		Amount:        100000,
		Money:         100,
		TradeNo:       tradeNo,
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    1_700_000_000,
		CompleteTime:  1_700_000_100,
		Status:        status,
	}
	require.NoError(t, model.DB.Create(topUp).Error)
	return topUp
}

func validPersonalInvoiceControllerRequest(topUpID int) model.InvoiceCreateRequest {
	return model.InvoiceCreateRequest{
		TopUpID:     topUpID,
		TitleType:   model.InvoiceTitleTypePersonal,
		InvoiceType: model.InvoiceTypeNormal,
		BuyerName:   "Personal Buyer",
		Email:       "buyer@example.com",
		Remark:      "personal invoice",
	}
}

func invoiceTestRouter() *gin.Engine {
	router := gin.New()
	router.Use(sessions.Sessions("invoice_test_session", cookie.NewStore([]byte("invoice-test-secret"))))
	router.GET("/test-login/:id", func(c *gin.Context) {
		userID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			common.ApiError(c, err)
			return
		}
		session := sessions.Default(c)
		session.Set("username", "invoice-user")
		session.Set("role", common.RoleCommonUser)
		session.Set("id", userID)
		session.Set("status", common.UserStatusEnabled)
		session.Set("group", "default")
		if err := session.Save(); err != nil {
			common.ApiError(c, err)
			return
		}
		common.ApiSuccess(c, nil)
	})

	selfRoute := router.Group("/api/user")
	selfRoute.Use(middleware.UserAuth())
	{
		selfRoute.GET("/invoices", GetUserInvoices)
		selfRoute.POST("/invoices", middleware.CriticalRateLimit(), CreateInvoice)
		selfRoute.GET("/invoices/:id", GetUserInvoice)
	}
	return router
}

func performInvoiceRouterRequest(t *testing.T, router *gin.Engine, method string, target string, body any, userID int, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	requestBody := bytes.NewReader(nil)
	if body != nil {
		payload, err := common.Marshal(body)
		require.NoError(t, err)
		requestBody = bytes.NewReader(payload)
	}

	req := httptest.NewRequest(method, target, requestBody)
	req.Header.Set("Content-Type", "application/json")
	if userID > 0 {
		req.Header.Set("New-Api-User", strconv.Itoa(userID))
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func loginInvoiceTestRouter(t *testing.T, router *gin.Engine, userID int) []*http.Cookie {
	t.Helper()

	recorder := performInvoiceRouterRequest(t, router, http.MethodGet, "/test-login/"+strconv.Itoa(userID), nil, 0)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.True(t, decodeInvoiceAPIResponse(t, recorder).Success)

	result := recorder.Result()
	t.Cleanup(func() {
		_ = result.Body.Close()
	})
	return result.Cookies()
}

func TestCreateInvoiceCreatesPersonalNormalInvoice(t *testing.T) {
	setupInvoiceControllerTestDB(t)
	topUp := seedInvoiceControllerTopUp(t, 1, common.TopUpStatusSuccess, "invoice-controller-create")

	ctx, recorder := invoiceTestContext(t, http.MethodPost, "/api/user/invoices", validPersonalInvoiceControllerRequest(topUp.Id), 1)
	CreateInvoice(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	response := decodeInvoiceAPIResponse(t, recorder)
	require.True(t, response.Success, "response message: %s", response.Message)

	var invoice model.Invoice
	require.NoError(t, common.Unmarshal(response.Data, &invoice))
	assert.Equal(t, 1, invoice.UserID)
	assert.Equal(t, topUp.Id, invoice.TopUpID)
	assert.Equal(t, topUp.TradeNo, invoice.TradeNo)
	assert.Equal(t, model.InvoiceTitleTypePersonal, invoice.TitleType)
	assert.Equal(t, model.InvoiceTypeNormal, invoice.InvoiceType)
	assert.Equal(t, model.InvoiceStatusSubmitted, invoice.Status)
}

func TestCreateInvoiceRejectsDuplicate(t *testing.T) {
	setupInvoiceControllerTestDB(t)
	topUp := seedInvoiceControllerTopUp(t, 2, common.TopUpStatusSuccess, "invoice-controller-duplicate")
	req := validPersonalInvoiceControllerRequest(topUp.Id)

	firstCtx, firstRecorder := invoiceTestContext(t, http.MethodPost, "/api/user/invoices", req, 2)
	CreateInvoice(firstCtx)
	require.True(t, decodeInvoiceAPIResponse(t, firstRecorder).Success)

	secondCtx, secondRecorder := invoiceTestContext(t, http.MethodPost, "/api/user/invoices", req, 2)
	CreateInvoice(secondCtx)

	assert.Equal(t, http.StatusOK, secondRecorder.Code)
	response := decodeInvoiceAPIResponse(t, secondRecorder)
	assert.False(t, response.Success)
	assert.Equal(t, model.ErrInvoiceAlreadyExists.Error(), response.Message)
}

func TestGetUserInvoicesReturnsMergedRows(t *testing.T) {
	setupInvoiceControllerTestDB(t)
	appliedTopUp := seedInvoiceControllerTopUp(t, 3, common.TopUpStatusSuccess, "invoice-controller-list-applied")
	unappliedTopUp := seedInvoiceControllerTopUp(t, 3, common.TopUpStatusSuccess, "invoice-controller-list-unapplied")
	_, err := model.CreateInvoiceForTopUp(3, validPersonalInvoiceControllerRequest(appliedTopUp.Id))
	require.NoError(t, err)

	ctx, recorder := invoiceTestContext(t, http.MethodGet, "/api/user/invoices?p=1&page_size=10", nil, 3)
	GetUserInvoices(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	response := decodeInvoiceAPIResponse(t, recorder)
	require.True(t, response.Success, "response message: %s", response.Message)
	assert.NotContains(t, string(response.Data), `"invoice":`)
	assert.NotContains(t, string(response.Data), `"tax_id":`)
	assert.NotContains(t, string(response.Data), `"bank_account":`)
	assert.NotContains(t, string(response.Data), `"registered_address":`)
	assert.NotContains(t, string(response.Data), `"email":`)

	var page invoicePageResponse
	require.NoError(t, common.Unmarshal(response.Data, &page))
	assert.Equal(t, 1, page.Page)
	assert.Equal(t, 10, page.PageSize)
	assert.Equal(t, 2, page.Total)
	require.Len(t, page.Items, 2)

	rowsByTopUpID := make(map[int]model.InvoiceTopUpRow, len(page.Items))
	for _, row := range page.Items {
		rowsByTopUpID[row.TopUpID] = row
	}

	appliedRow := rowsByTopUpID[appliedTopUp.Id]
	assert.True(t, appliedRow.InvoiceApplied)
	require.NotNil(t, appliedRow.InvoiceID)
	assert.Equal(t, model.InvoiceStatusSubmitted, appliedRow.InvoiceStatus)

	unappliedRow := rowsByTopUpID[unappliedTopUp.Id]
	assert.False(t, unappliedRow.InvoiceApplied)
	assert.Nil(t, unappliedRow.InvoiceID)
}

func TestGetUserInvoiceIsolatesUsersAndMapsMissingToNotFound(t *testing.T) {
	setupInvoiceControllerTestDB(t)
	topUp := seedInvoiceControllerTopUp(t, 4, common.TopUpStatusSuccess, "invoice-controller-detail")
	invoice, err := model.CreateInvoiceForTopUp(4, validPersonalInvoiceControllerRequest(topUp.Id))
	require.NoError(t, err)

	ownCtx, ownRecorder := invoiceTestContext(t, http.MethodGet, "/api/user/invoices/"+strconv.Itoa(invoice.Id), nil, 4)
	ownCtx.Params = gin.Params{{Key: "id", Value: strconv.Itoa(invoice.Id)}}
	GetUserInvoice(ownCtx)

	ownResponse := decodeInvoiceAPIResponse(t, ownRecorder)
	require.True(t, ownResponse.Success, "response message: %s", ownResponse.Message)

	var detail model.Invoice
	require.NoError(t, common.Unmarshal(ownResponse.Data, &detail))
	assert.Equal(t, invoice.Id, detail.Id)
	assert.Equal(t, 4, detail.UserID)

	otherCtx, otherRecorder := invoiceTestContext(t, http.MethodGet, "/api/user/invoices/"+strconv.Itoa(invoice.Id), nil, 5)
	otherCtx.Params = gin.Params{{Key: "id", Value: strconv.Itoa(invoice.Id)}}
	GetUserInvoice(otherCtx)

	otherResponse := decodeInvoiceAPIResponse(t, otherRecorder)
	assert.False(t, otherResponse.Success)
	assert.Equal(t, invoiceNotFoundMessage, otherResponse.Message)

	invalidCtx, invalidRecorder := invoiceTestContext(t, http.MethodGet, "/api/user/invoices/0", nil, 4)
	invalidCtx.Params = gin.Params{{Key: "id", Value: "0"}}
	GetUserInvoice(invalidCtx)

	invalidResponse := decodeInvoiceAPIResponse(t, invalidRecorder)
	assert.False(t, invalidResponse.Success)
	assert.Equal(t, invoiceNotFoundMessage, invalidResponse.Message)

	missingCtx, missingRecorder := invoiceTestContext(t, http.MethodGet, "/api/user/invoices/999999", nil, 4)
	missingCtx.Params = gin.Params{{Key: "id", Value: "999999"}}
	GetUserInvoice(missingCtx)

	missingResponse := decodeInvoiceAPIResponse(t, missingRecorder)
	assert.False(t, missingResponse.Success)
	assert.Equal(t, invoiceNotFoundMessage, missingResponse.Message)
}

func TestCreateInvoiceRejectsBadJSON(t *testing.T) {
	setupInvoiceControllerTestDB(t)

	ctx, recorder := invoiceTestContext(t, http.MethodPost, "/api/user/invoices", "{", 6)
	CreateInvoice(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	response := decodeInvoiceAPIResponse(t, recorder)
	assert.False(t, response.Success)
	assert.Equal(t, invalidParamsMessage, response.Message)
}

func TestInvoiceRoutesRequireAuthAndWirePost(t *testing.T) {
	setupInvoiceControllerTestDB(t)
	router := invoiceTestRouter()
	topUp := seedInvoiceControllerTopUp(t, 7, common.TopUpStatusSuccess, "invoice-controller-route-post")
	req := validPersonalInvoiceControllerRequest(topUp.Id)

	unauthenticatedRecorder := performInvoiceRouterRequest(t, router, http.MethodGet, "/api/user/invoices", nil, 0)
	assert.Equal(t, http.StatusUnauthorized, unauthenticatedRecorder.Code)
	unauthenticatedResponse := decodeInvoiceAPIResponse(t, unauthenticatedRecorder)
	assert.False(t, unauthenticatedResponse.Success)

	cookies := loginInvoiceTestRouter(t, router, 7)
	postRecorder := performInvoiceRouterRequest(t, router, http.MethodPost, "/api/user/invoices", req, 7, cookies...)
	assert.Equal(t, http.StatusOK, postRecorder.Code)
	postResponse := decodeInvoiceAPIResponse(t, postRecorder)
	require.True(t, postResponse.Success, "response message: %s", postResponse.Message)

	var invoice model.Invoice
	require.NoError(t, common.Unmarshal(postResponse.Data, &invoice))
	assert.Equal(t, 7, invoice.UserID)
	assert.Equal(t, topUp.Id, invoice.TopUpID)
}
