package model

import (
	"errors"
	"strings"
	"sync"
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

func validPersonalInvoiceCreateRequest(topUpID int) InvoiceCreateRequest {
	return InvoiceCreateRequest{
		TopUpID:     topUpID,
		TitleType:   InvoiceTitleTypePersonal,
		InvoiceType: InvoiceTypeNormal,
		BuyerName:   "Personal Buyer",
		Email:       "buyer@example.com",
		Remark:      "personal invoice",
	}
}

func validCompanySpecialInvoiceCreateRequest(topUpID int) InvoiceCreateRequest {
	req := validInvoiceCreateRequest(topUpID)
	req.InvoiceType = InvoiceTypeSpecial
	req.RegisteredAddress = "Shanghai Test Road 1"
	req.RegisteredPhone = "021-12345678"
	req.BankName = "Test Bank"
	req.BankAccount = "6222000000000000"
	return req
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

func TestValidateInvoiceCreateRequest_RejectsOverlongVarcharField(t *testing.T) {
	req := validInvoiceCreateRequest(1)
	req.TaxID = strings.Repeat("1", 101)

	requireInvoiceValidationErrorContains(t, req, "纳税人识别号")
}

func TestValidateInvoiceCreateRequest_RejectsOverlongTextField(t *testing.T) {
	req := validInvoiceCreateRequest(1)
	req.Remark = strings.Repeat("a", 2001)

	requireInvoiceValidationErrorContains(t, req, "备注")
}

func TestValidateInvoiceCreateRequest_RejectsDisplayNameEmail(t *testing.T) {
	req := validInvoiceCreateRequest(1)
	req.Email = "Finance <finance@example.com>"

	requireInvoiceValidationErrorContains(t, req, "接收邮箱格式不正确")
}

func TestValidateInvoiceCreateRequest_RejectsCompanyOnlyFieldsForPersonalInvoice(t *testing.T) {
	req := validPersonalInvoiceCreateRequest(1)
	req.TaxID = "91310000MA1K000000"
	req.BankName = "Test Bank"

	requireInvoiceValidationErrorContains(t, req, "个人发票不能填写企业开票信息")
}

func TestCreateInvoiceForTopUp_CreatesPersonalNormalInvoice(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 106, common.TopUpStatusSuccess, "invoice-personal-normal")

	invoice, err := CreateInvoiceForTopUp(106, validPersonalInvoiceCreateRequest(topUp.Id))
	require.NoError(t, err)
	require.NotNil(t, invoice)
	assert.Equal(t, InvoiceTitleTypePersonal, invoice.TitleType)
	assert.Equal(t, InvoiceTypeNormal, invoice.InvoiceType)
	assert.Empty(t, invoice.TaxID)
	assert.Empty(t, invoice.RegisteredAddress)
	assert.Empty(t, invoice.RegisteredPhone)
	assert.Empty(t, invoice.BankName)
	assert.Empty(t, invoice.BankAccount)
}

func TestCreateInvoiceForTopUp_CreatesCompanySpecialInvoice(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 107, common.TopUpStatusSuccess, "invoice-company-special")

	invoice, err := CreateInvoiceForTopUp(107, validCompanySpecialInvoiceCreateRequest(topUp.Id))
	require.NoError(t, err)
	require.NotNil(t, invoice)
	assert.Equal(t, InvoiceTitleTypeCompany, invoice.TitleType)
	assert.Equal(t, InvoiceTypeSpecial, invoice.InvoiceType)
	assert.Equal(t, "Shanghai Test Road 1", invoice.RegisteredAddress)
	assert.Equal(t, "021-12345678", invoice.RegisteredPhone)
	assert.Equal(t, "Test Bank", invoice.BankName)
	assert.Equal(t, "6222000000000000", invoice.BankAccount)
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

func TestCreateInvoiceForTopUp_DBLevelDuplicateConflictReturnsAlreadyExists(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 111, common.TopUpStatusSuccess, "invoice-db-conflict")
	req := validInvoiceCreateRequest(topUp.Id)

	var once sync.Once
	var callbackErr error
	callbackName := "test:inject-invoice-duplicate-conflict"
	require.NoError(t, DB.Callback().Create().Before("gorm:create").Register(callbackName, func(tx *gorm.DB) {
		if tx.Statement == nil || tx.Statement.Schema == nil || tx.Statement.Schema.Name != "Invoice" {
			return
		}
		invoice, ok := tx.Statement.Dest.(*Invoice)
		if !ok {
			return
		}
		once.Do(func() {
			callbackErr = tx.Exec(
				`INSERT INTO invoices (
					user_id, topup_id, trade_no, amount, money, payment_method,
					title_type, invoice_type, buyer_name, tax_id,
					registered_address, registered_phone, bank_name, bank_account,
					email, remark, status, created_at, updated_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				invoice.UserID, invoice.TopUpID, invoice.TradeNo, invoice.Amount, invoice.Money, invoice.PaymentMethod,
				invoice.TitleType, invoice.InvoiceType, invoice.BuyerName, invoice.TaxID,
				invoice.RegisteredAddress, invoice.RegisteredPhone, invoice.BankName, invoice.BankAccount,
				invoice.Email, invoice.Remark, invoice.Status, int64(1), int64(1),
			).Error
		})
	}))
	t.Cleanup(func() {
		_ = DB.Callback().Create().Remove(callbackName)
	})

	invoice, err := CreateInvoiceForTopUp(111, req)
	require.NoError(t, callbackErr)
	assert.Nil(t, invoice)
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

func TestGetUserInvoiceByID_IsolatesByUser(t *testing.T) {
	cleanup := setupInvoiceTestDB(t)
	t.Cleanup(cleanup)

	topUp := insertInvoiceTestTopUp(t, 109, common.TopUpStatusSuccess, "invoice-user-isolation")
	invoice, err := CreateInvoiceForTopUp(109, validInvoiceCreateRequest(topUp.Id))
	require.NoError(t, err)

	ownInvoice, err := GetUserInvoiceByID(109, invoice.Id)
	require.NoError(t, err)
	require.NotNil(t, ownInvoice)
	assert.Equal(t, invoice.Id, ownInvoice.Id)

	otherInvoice, err := GetUserInvoiceByID(110, invoice.Id)
	assert.Nil(t, otherInvoice)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
