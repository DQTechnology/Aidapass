package model

import (
	"errors"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupInvoiceTestDB(t *testing.T) func() {
	t.Helper()

	prevDB := DB
	prevUsingSQLite := common.UsingSQLite
	prevUsingMySQL := common.UsingMySQL
	prevUsingPostgreSQL := common.UsingPostgreSQL
	prevRedisEnabled := common.RedisEnabled

	db, err := gorm.Open(sqlite.Open("file:invoice_test?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&TopUp{}, &Invoice{}))

	DB = db
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.RedisEnabled = false

	return func() {
		DB = prevDB
		common.UsingSQLite = prevUsingSQLite
		common.UsingMySQL = prevUsingMySQL
		common.UsingPostgreSQL = prevUsingPostgreSQL
		common.RedisEnabled = prevRedisEnabled

		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	}
}

func validInvoiceCreateRequest(topUpID int) InvoiceCreateRequest {
	return InvoiceCreateRequest{
		TopUpID:     topUpID,
		TitleType:   InvoiceTitleTypeCompany,
		InvoiceType: InvoiceTypeNormal,
		BuyerName:   "Acme Co",
		TaxID:       "91310000MA1K000000",
		Email:       "finance@example.com",
		Remark:      "monthly invoice",
	}
}

func insertInvoiceTestTopUp(t *testing.T, userID int, status string, tradeNo string) *TopUp {
	t.Helper()

	topUp := &TopUp{
		UserId:        userID,
		Amount:        100,
		Money:         99.5,
		TradeNo:       tradeNo,
		PaymentMethod: PaymentMethodWxpay,
		CreateTime:    1_700_000_000,
		CompleteTime:  1_700_000_100,
		Status:        status,
	}
	require.NoError(t, DB.Create(topUp).Error)
	return topUp
}

func requireInvoiceValidationErrorContains(t *testing.T, req InvoiceCreateRequest, want string) {
	t.Helper()

	err := ValidateInvoiceCreateRequest(req)
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), want), "error %q should contain %q", err.Error(), want)
}

func TestValidateInvoiceCreateRequest_RejectsPersonalSpecialInvoice(t *testing.T) {
	req := validInvoiceCreateRequest(1)
	req.TitleType = InvoiceTitleTypePersonal
	req.InvoiceType = InvoiceTypeSpecial
	req.TaxID = ""

	requireInvoiceValidationErrorContains(t, req, "个人抬头不能申请专票")
}

func TestValidateInvoiceCreateRequest_CompanyNormalRequiresTaxID(t *testing.T) {
	req := validInvoiceCreateRequest(1)
	req.TaxID = "  "

	requireInvoiceValidationErrorContains(t, req, "纳税人识别号")
}

func TestValidateInvoiceCreateRequest_CompanySpecialRequiresRegisteredAddress(t *testing.T) {
	req := validInvoiceCreateRequest(1)
	req.InvoiceType = InvoiceTypeSpecial
	req.RegisteredAddress = " "
	req.RegisteredPhone = "021-12345678"
	req.BankName = "Test Bank"
	req.BankAccount = "6222000000000000"

	requireInvoiceValidationErrorContains(t, req, "注册地址")
}

func TestCreateInvoiceForTopUp_CreatesSubmittedInvoiceAndRejectsDuplicate(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 101, common.TopUpStatusSuccess, "invoice-success-topup")
	req := validInvoiceCreateRequest(topUp.Id)

	invoice, err := CreateInvoiceForTopUp(101, req)
	require.NoError(t, err)
	require.NotNil(t, invoice)
	assert.Equal(t, 101, invoice.UserID)
	assert.Equal(t, topUp.Id, invoice.TopUpID)
	assert.Equal(t, topUp.TradeNo, invoice.TradeNo)
	assert.Equal(t, topUp.Amount, invoice.Amount)
	assert.Equal(t, topUp.Money, invoice.Money)
	assert.Equal(t, topUp.PaymentMethod, invoice.PaymentMethod)
	assert.Equal(t, InvoiceStatusSubmitted, invoice.Status)

	duplicate, err := CreateInvoiceForTopUp(101, req)
	assert.Nil(t, duplicate)
	assert.ErrorIs(t, err, ErrInvoiceAlreadyExists)
}

func TestCreateInvoiceForTopUp_RejectsNonSuccessTopUp(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 102, common.TopUpStatusPending, "invoice-pending-topup")
	req := validInvoiceCreateRequest(topUp.Id)

	invoice, err := CreateInvoiceForTopUp(102, req)
	assert.Nil(t, invoice)
	assert.ErrorIs(t, err, ErrInvoiceTopUpNotSuccess)
}

func TestListUserInvoiceRows_MergesSubmittedInvoiceIntoSuccessfulTopUpRow(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 103, common.TopUpStatusSuccess, "invoice-list-topup")
	invoice, err := CreateInvoiceForTopUp(103, validInvoiceCreateRequest(topUp.Id))
	require.NoError(t, err)

	rows, total, err := ListUserInvoiceRows(103, common.PageInfo{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, rows, 1)

	row := rows[0]
	assert.Equal(t, topUp.Id, row.TopUpID)
	assert.Equal(t, topUp.TradeNo, row.TradeNo)
	assert.Equal(t, topUp.Amount, row.Amount)
	assert.Equal(t, topUp.Money, row.Money)
	assert.Equal(t, topUp.PaymentMethod, row.PaymentMethod)
	assert.True(t, row.InvoiceApplied)
	require.NotNil(t, row.InvoiceID)
	assert.Equal(t, invoice.Id, *row.InvoiceID)
	assert.Equal(t, InvoiceStatusSubmitted, row.InvoiceStatus)
	require.NotNil(t, row.Invoice)
	assert.Equal(t, invoice.Id, row.Invoice.Id)
}

func TestListUserInvoiceRows_ReturnsEmptySliceWhenNoSuccessfulTopUps(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	rows, total, err := ListUserInvoiceRows(104, common.PageInfo{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.NotNil(t, rows)
	assert.Empty(t, rows)
}

func TestCreateInvoiceForTopUp_RejectsMissingTopUp(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	invoice, err := CreateInvoiceForTopUp(105, validInvoiceCreateRequest(999))
	assert.Nil(t, invoice)
	assert.True(t, errors.Is(err, ErrInvoiceTopUpNotFound))
}
