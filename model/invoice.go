package model

import (
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	InvoiceTitleTypePersonal = "personal"
	InvoiceTitleTypeCompany  = "company"

	InvoiceTypeNormal  = "normal"
	InvoiceTypeSpecial = "special"

	InvoiceStatusSubmitted = "submitted"

	invoiceBuyerNameMaxLength         = 255
	invoiceTaxIDMaxLength             = 100
	invoiceRegisteredAddressMaxLength = 2000
	invoiceRegisteredPhoneMaxLength   = 100
	invoiceBankNameMaxLength          = 255
	invoiceBankAccountMaxLength       = 100
	invoiceEmailMaxLength             = 255
	invoiceRemarkMaxLength            = 2000
)

var (
	ErrInvoiceTopUpNotFound   = errors.New("充值订单不存在")
	ErrInvoiceTopUpNotSuccess = errors.New("充值订单未成功")
	ErrInvoiceAlreadyExists   = errors.New("该充值订单已提交过发票申请")
)

type Invoice struct {
	Id                int     `json:"id"`
	UserID            int     `json:"user_id" gorm:"column:user_id;not null;uniqueIndex:idx_invoice_user_topup"`
	TopUpID           int     `json:"topup_id" gorm:"column:topup_id;not null;uniqueIndex:idx_invoice_user_topup"`
	TradeNo           string  `json:"trade_no" gorm:"type:varchar(255);index"`
	Amount            int64   `json:"amount"`
	Money             float64 `json:"money"`
	PaymentMethod     string  `json:"payment_method" gorm:"type:varchar(50)"`
	TitleType         string  `json:"title_type" gorm:"type:varchar(20);not null"`
	InvoiceType       string  `json:"invoice_type" gorm:"type:varchar(20);not null"`
	BuyerName         string  `json:"buyer_name" gorm:"type:varchar(255);not null"`
	TaxID             string  `json:"tax_id" gorm:"type:varchar(100)"`
	RegisteredAddress string  `json:"registered_address" gorm:"type:text"`
	RegisteredPhone   string  `json:"registered_phone" gorm:"type:varchar(100)"`
	BankName          string  `json:"bank_name" gorm:"type:varchar(255)"`
	BankAccount       string  `json:"bank_account" gorm:"type:varchar(100)"`
	Email             string  `json:"email" gorm:"type:varchar(255);not null"`
	Remark            string  `json:"remark" gorm:"type:text"`
	Status            string  `json:"status" gorm:"type:varchar(20);not null;index"`
	CreatedAt         int64   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         int64   `json:"updated_at" gorm:"autoUpdateTime"`
}

type InvoiceCreateRequest struct {
	TopUpID           int    `json:"topup_id"`
	TitleType         string `json:"title_type"`
	InvoiceType       string `json:"invoice_type"`
	BuyerName         string `json:"buyer_name"`
	TaxID             string `json:"tax_id"`
	RegisteredAddress string `json:"registered_address"`
	RegisteredPhone   string `json:"registered_phone"`
	BankName          string `json:"bank_name"`
	BankAccount       string `json:"bank_account"`
	Email             string `json:"email"`
	Remark            string `json:"remark"`
}

type InvoiceTopUpRow struct {
	TopUpID       int     `json:"topup_id"`
	UserID        int     `json:"user_id"`
	Amount        int64   `json:"amount"`
	Money         float64 `json:"money"`
	TradeNo       string  `json:"trade_no"`
	PaymentMethod string  `json:"payment_method"`
	CreateTime    int64   `json:"create_time"`
	CompleteTime  int64   `json:"complete_time"`
	Status        string  `json:"status"`

	InvoiceApplied bool   `json:"invoice_applied"`
	InvoiceID      *int   `json:"invoice_id"`
	InvoiceStatus  string `json:"invoice_status"`
}

func ValidateInvoiceCreateRequest(req InvoiceCreateRequest) error {
	normalized := req
	return normalizeAndValidateInvoiceCreateRequest(&normalized)
}

func CreateInvoiceForTopUp(userID int, req InvoiceCreateRequest) (*Invoice, error) {
	normalized := req
	if err := normalizeAndValidateInvoiceCreateRequest(&normalized); err != nil {
		return nil, err
	}

	invoice := &Invoice{}
	err := DB.Transaction(func(tx *gorm.DB) error {
		var topUp TopUp
		if err := tx.Where("id = ? AND user_id = ?", normalized.TopUpID, userID).First(&topUp).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceTopUpNotFound
			}
			return err
		}
		if topUp.Status != common.TopUpStatusSuccess {
			return ErrInvoiceTopUpNotSuccess
		}

		*invoice = Invoice{
			UserID:            userID,
			TopUpID:           topUp.Id,
			TradeNo:           topUp.TradeNo,
			Amount:            topUp.Amount,
			Money:             topUp.Money,
			PaymentMethod:     topUp.PaymentMethod,
			TitleType:         normalized.TitleType,
			InvoiceType:       normalized.InvoiceType,
			BuyerName:         normalized.BuyerName,
			TaxID:             normalized.TaxID,
			RegisteredAddress: normalized.RegisteredAddress,
			RegisteredPhone:   normalized.RegisteredPhone,
			BankName:          normalized.BankName,
			BankAccount:       normalized.BankAccount,
			Email:             normalized.Email,
			Remark:            normalized.Remark,
			Status:            InvoiceStatusSubmitted,
		}
		result := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "topup_id"}},
			DoNothing: true,
		}).Create(invoice)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrInvoiceAlreadyExists
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}

func GetUserInvoiceByID(userID int, invoiceID int) (*Invoice, error) {
	var invoice Invoice
	if err := DB.Where("id = ? AND user_id = ?", invoiceID, userID).First(&invoice).Error; err != nil {
		return nil, err
	}
	return &invoice, nil
}

func ListUserInvoiceRows(userID int, pageInfo common.PageInfo) ([]InvoiceTopUpRow, int64, error) {
	if pageInfo.Page < 1 {
		pageInfo.Page = 1
	}
	if pageInfo.PageSize <= 0 {
		pageInfo.PageSize = common.ItemsPerPage
	}

	query := DB.Model(&TopUp{}).Where("user_id = ? AND status = ?", userID, common.TopUpStatusSuccess)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var topUps []TopUp
	if err := query.Order("id desc").
		Limit(pageInfo.GetPageSize()).
		Offset(pageInfo.GetStartIdx()).
		Find(&topUps).Error; err != nil {
		return nil, 0, err
	}
	if len(topUps) == 0 {
		return []InvoiceTopUpRow{}, total, nil
	}

	topUpIDs := make([]int, 0, len(topUps))
	for _, topUp := range topUps {
		topUpIDs = append(topUpIDs, topUp.Id)
	}

	var invoices []Invoice
	if err := DB.Select("id", "topup_id", "status").
		Where("user_id = ? AND topup_id IN ?", userID, topUpIDs).
		Find(&invoices).Error; err != nil {
		return nil, 0, err
	}
	invoiceByTopUpID := make(map[int]*Invoice, len(invoices))
	for i := range invoices {
		invoiceByTopUpID[invoices[i].TopUpID] = &invoices[i]
	}

	rows := make([]InvoiceTopUpRow, 0, len(topUps))
	for _, topUp := range topUps {
		row := InvoiceTopUpRow{
			TopUpID:       topUp.Id,
			UserID:        topUp.UserId,
			Amount:        topUp.Amount,
			Money:         topUp.Money,
			TradeNo:       topUp.TradeNo,
			PaymentMethod: topUp.PaymentMethod,
			CreateTime:    topUp.CreateTime,
			CompleteTime:  topUp.CompleteTime,
			Status:        topUp.Status,
		}
		if invoice, ok := invoiceByTopUpID[topUp.Id]; ok {
			row.InvoiceApplied = true
			row.InvoiceID = &invoice.Id
			row.InvoiceStatus = invoice.Status
		}
		rows = append(rows, row)
	}
	return rows, total, nil
}

func normalizeAndValidateInvoiceCreateRequest(req *InvoiceCreateRequest) error {
	req.TitleType = strings.TrimSpace(req.TitleType)
	req.InvoiceType = strings.TrimSpace(req.InvoiceType)
	req.BuyerName = strings.TrimSpace(req.BuyerName)
	req.TaxID = strings.TrimSpace(req.TaxID)
	req.RegisteredAddress = strings.TrimSpace(req.RegisteredAddress)
	req.RegisteredPhone = strings.TrimSpace(req.RegisteredPhone)
	req.BankName = strings.TrimSpace(req.BankName)
	req.BankAccount = strings.TrimSpace(req.BankAccount)
	req.Email = strings.TrimSpace(req.Email)
	req.Remark = strings.TrimSpace(req.Remark)

	if req.TopUpID <= 0 {
		return errors.New("充值订单ID无效")
	}
	if req.TitleType != InvoiceTitleTypePersonal && req.TitleType != InvoiceTitleTypeCompany {
		return errors.New("抬头类型无效")
	}
	if req.InvoiceType != InvoiceTypeNormal && req.InvoiceType != InvoiceTypeSpecial {
		return errors.New("发票类型无效")
	}
	if req.BuyerName == "" {
		return errors.New("发票抬头不能为空")
	}
	if err := validateInvoiceFieldLength(req.BuyerName, "发票抬头", invoiceBuyerNameMaxLength); err != nil {
		return err
	}
	if err := validateInvoiceFieldLength(req.TaxID, "纳税人识别号", invoiceTaxIDMaxLength); err != nil {
		return err
	}
	if err := validateInvoiceFieldLength(req.RegisteredAddress, "注册地址", invoiceRegisteredAddressMaxLength); err != nil {
		return err
	}
	if err := validateInvoiceFieldLength(req.RegisteredPhone, "注册电话", invoiceRegisteredPhoneMaxLength); err != nil {
		return err
	}
	if err := validateInvoiceFieldLength(req.BankName, "开户行", invoiceBankNameMaxLength); err != nil {
		return err
	}
	if err := validateInvoiceFieldLength(req.BankAccount, "银行账号", invoiceBankAccountMaxLength); err != nil {
		return err
	}
	if req.Email == "" {
		return errors.New("接收邮箱不能为空")
	}
	if err := validateInvoiceFieldLength(req.Email, "接收邮箱", invoiceEmailMaxLength); err != nil {
		return err
	}
	parsedEmail, err := mail.ParseAddress(req.Email)
	if err != nil || parsedEmail.Address != req.Email {
		return errors.New("接收邮箱格式不正确")
	}
	if err := validateInvoiceFieldLength(req.Remark, "备注", invoiceRemarkMaxLength); err != nil {
		return err
	}
	if req.TitleType == InvoiceTitleTypePersonal && req.InvoiceType == InvoiceTypeSpecial {
		return errors.New("个人抬头不能申请专票")
	}
	if req.TitleType == InvoiceTitleTypePersonal && hasCompanyInvoiceFields(*req) {
		return errors.New("个人发票不能填写企业开票信息")
	}
	if req.TitleType == InvoiceTitleTypeCompany {
		if req.TaxID == "" {
			return errors.New("企业发票必须填写纳税人识别号")
		}
		if req.InvoiceType == InvoiceTypeSpecial {
			if req.RegisteredAddress == "" {
				return errors.New("企业专票必须填写注册地址")
			}
			if req.RegisteredPhone == "" {
				return errors.New("企业专票必须填写注册电话")
			}
			if req.BankName == "" {
				return errors.New("企业专票必须填写开户行")
			}
			if req.BankAccount == "" {
				return errors.New("企业专票必须填写银行账号")
			}
		}
	}
	return nil
}

func validateInvoiceFieldLength(value string, label string, maxLength int) error {
	if value == "" || utf8.RuneCountInString(value) <= maxLength {
		return nil
	}
	return errors.New(label + "不能超过" + strconv.Itoa(maxLength) + "个字符")
}

func hasCompanyInvoiceFields(req InvoiceCreateRequest) bool {
	return req.TaxID != "" ||
		req.RegisteredAddress != "" ||
		req.RegisteredPhone != "" ||
		req.BankName != "" ||
		req.BankAccount != ""
}
