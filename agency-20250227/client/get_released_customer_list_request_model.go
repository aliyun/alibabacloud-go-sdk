// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReleasedCustomerListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActualReleaseDateEnd(v int64) *GetReleasedCustomerListRequest
	GetActualReleaseDateEnd() *int64
	SetActualReleaseDateStart(v int64) *GetReleasedCustomerListRequest
	GetActualReleaseDateStart() *int64
	SetActualReleaseReason(v int32) *GetReleasedCustomerListRequest
	GetActualReleaseReason() *int32
	SetBusinessRelationType(v int32) *GetReleasedCustomerListRequest
	GetBusinessRelationType() *int32
	SetCashBalanceMax(v float64) *GetReleasedCustomerListRequest
	GetCashBalanceMax() *float64
	SetCashBalanceMin(v float64) *GetReleasedCustomerListRequest
	GetCashBalanceMin() *float64
	SetCustomerAccount(v string) *GetReleasedCustomerListRequest
	GetCustomerAccount() *string
	SetCustomerClassification(v string) *GetReleasedCustomerListRequest
	GetCustomerClassification() *string
	SetCustomerPk(v int64) *GetReleasedCustomerListRequest
	GetCustomerPk() *int64
	SetCustomerRebateType(v int32) *GetReleasedCustomerListRequest
	GetCustomerRebateType() *int32
	SetPageNum(v int32) *GetReleasedCustomerListRequest
	GetPageNum() *int32
	SetPageSize(v int32) *GetReleasedCustomerListRequest
	GetPageSize() *int32
	SetPaymentNotificationStatus(v int32) *GetReleasedCustomerListRequest
	GetPaymentNotificationStatus() *int32
	SetPendingInvoiceAmountMax(v float64) *GetReleasedCustomerListRequest
	GetPendingInvoiceAmountMax() *float64
	SetPendingInvoiceAmountMin(v float64) *GetReleasedCustomerListRequest
	GetPendingInvoiceAmountMin() *float64
	SetRealName(v string) *GetReleasedCustomerListRequest
	GetRealName() *string
	SetReportType(v int32) *GetReleasedCustomerListRequest
	GetReportType() *int32
}

type GetReleasedCustomerListRequest struct {
	// The end time of the actual release. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1741008566000
	ActualReleaseDateEnd *int64 `json:"ActualReleaseDateEnd,omitempty" xml:"ActualReleaseDateEnd,omitempty"`
	// The start time of the actual release. The value is a millisecond timestamp and cannot be later than the end time.
	//
	// example:
	//
	// 1727789348000
	ActualReleaseDateStart *int64 `json:"ActualReleaseDateStart,omitempty" xml:"ActualReleaseDateStart,omitempty"`
	// The actual release reason. Valid values:
	//
	// - 2: No consumption in 60 days.
	//
	// - 3: No consumption in the last 12 months.
	//
	// - 4: No consumption in 90 days.
	//
	// - 5: Consumption did not reach 10,000 CNY within 12 months after association.
	//
	// - 6: Distribution relationship unbound through a ticket.
	//
	// - 7: Customer account closed.
	//
	// - 10: MaaS association consumption did not meet the standard within 30 days.
	//
	// - 11: MaaS association consumption did not meet the standard within 60 days.
	//
	// example:
	//
	// 2
	ActualReleaseReason *int32 `json:"ActualReleaseReason,omitempty" xml:"ActualReleaseReason,omitempty"`
	// The account association type. Valid values:
	//
	// - 1: Cloud association.
	//
	// - 2: MaaS association.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The maximum cash balance of the account.
	//
	// example:
	//
	// 1000
	CashBalanceMax *float64 `json:"CashBalanceMax,omitempty" xml:"CashBalanceMax,omitempty"`
	// The minimum cash balance of the account.
	//
	// example:
	//
	// 0
	CashBalanceMin *float64 `json:"CashBalanceMin,omitempty" xml:"CashBalanceMin,omitempty"`
	// The customer account.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The customer classification. Valid values:
	//
	// - 1: Domestic channel.
	//
	// - 2: Partner customer.
	//
	// - 3: Associated customer after public pool open report.
	//
	// - 4: International customer.
	//
	// - 5: Domestic direct sales.
	//
	// - 6: Telesales.
	//
	// - 7: Other.
	//
	// - 8: Public pool.
	//
	// example:
	//
	// 2
	CustomerClassification *string `json:"CustomerClassification,omitempty" xml:"CustomerClassification,omitempty"`
	// The account ID, which is the customer UID.
	//
	// example:
	//
	// 123456
	CustomerPk *int64 `json:"CustomerPk,omitempty" xml:"CustomerPk,omitempty"`
	// The transaction mode. Valid values:
	//
	// - 1: Domestic agency.
	//
	// - 2: Domestic payment on behalf.
	//
	// example:
	//
	// 1
	CustomerRebateType *int32 `json:"CustomerRebateType,omitempty" xml:"CustomerRebateType,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page. Default value: 50. Maximum value: 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The notification status for payment on behalf. Valid values:
	//
	// - 0: Not pushed.
	//
	// - 1: Pending to take effect.
	//
	// - 2: In effect.
	//
	// - 3: Voided.
	//
	// example:
	//
	// 2
	PaymentNotificationStatus *int32 `json:"PaymentNotificationStatus,omitempty" xml:"PaymentNotificationStatus,omitempty"`
	// The maximum pending invoice amount.
	//
	// example:
	//
	// 1000
	PendingInvoiceAmountMax *float64 `json:"PendingInvoiceAmountMax,omitempty" xml:"PendingInvoiceAmountMax,omitempty"`
	// The minimum pending invoice amount.
	//
	// example:
	//
	// 0
	PendingInvoiceAmountMin *float64 `json:"PendingInvoiceAmountMin,omitempty" xml:"PendingInvoiceAmountMin,omitempty"`
	// The real-name verification name.
	//
	// example:
	//
	// Zhang San
	RealName *string `json:"RealName,omitempty" xml:"RealName,omitempty"`
	// The report type. Valid values:
	//
	// - 1: Purely new customer.
	//
	// - 2: Public pool without consumption.
	//
	// - 3: Opportunity report.
	//
	// - 4: Public pool with consumption.
	//
	// For MaaS associations, valid values are 1 (Purely new customer) and 2 (Existing account customer).
	//
	// example:
	//
	// 1
	ReportType *int32 `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
}

func (s GetReleasedCustomerListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetReleasedCustomerListRequest) GoString() string {
	return s.String()
}

func (s *GetReleasedCustomerListRequest) GetActualReleaseDateEnd() *int64 {
	return s.ActualReleaseDateEnd
}

func (s *GetReleasedCustomerListRequest) GetActualReleaseDateStart() *int64 {
	return s.ActualReleaseDateStart
}

func (s *GetReleasedCustomerListRequest) GetActualReleaseReason() *int32 {
	return s.ActualReleaseReason
}

func (s *GetReleasedCustomerListRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetReleasedCustomerListRequest) GetCashBalanceMax() *float64 {
	return s.CashBalanceMax
}

func (s *GetReleasedCustomerListRequest) GetCashBalanceMin() *float64 {
	return s.CashBalanceMin
}

func (s *GetReleasedCustomerListRequest) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetReleasedCustomerListRequest) GetCustomerClassification() *string {
	return s.CustomerClassification
}

func (s *GetReleasedCustomerListRequest) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetReleasedCustomerListRequest) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetReleasedCustomerListRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetReleasedCustomerListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetReleasedCustomerListRequest) GetPaymentNotificationStatus() *int32 {
	return s.PaymentNotificationStatus
}

func (s *GetReleasedCustomerListRequest) GetPendingInvoiceAmountMax() *float64 {
	return s.PendingInvoiceAmountMax
}

func (s *GetReleasedCustomerListRequest) GetPendingInvoiceAmountMin() *float64 {
	return s.PendingInvoiceAmountMin
}

func (s *GetReleasedCustomerListRequest) GetRealName() *string {
	return s.RealName
}

func (s *GetReleasedCustomerListRequest) GetReportType() *int32 {
	return s.ReportType
}

func (s *GetReleasedCustomerListRequest) SetActualReleaseDateEnd(v int64) *GetReleasedCustomerListRequest {
	s.ActualReleaseDateEnd = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetActualReleaseDateStart(v int64) *GetReleasedCustomerListRequest {
	s.ActualReleaseDateStart = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetActualReleaseReason(v int32) *GetReleasedCustomerListRequest {
	s.ActualReleaseReason = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetBusinessRelationType(v int32) *GetReleasedCustomerListRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetCashBalanceMax(v float64) *GetReleasedCustomerListRequest {
	s.CashBalanceMax = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetCashBalanceMin(v float64) *GetReleasedCustomerListRequest {
	s.CashBalanceMin = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetCustomerAccount(v string) *GetReleasedCustomerListRequest {
	s.CustomerAccount = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetCustomerClassification(v string) *GetReleasedCustomerListRequest {
	s.CustomerClassification = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetCustomerPk(v int64) *GetReleasedCustomerListRequest {
	s.CustomerPk = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetCustomerRebateType(v int32) *GetReleasedCustomerListRequest {
	s.CustomerRebateType = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetPageNum(v int32) *GetReleasedCustomerListRequest {
	s.PageNum = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetPageSize(v int32) *GetReleasedCustomerListRequest {
	s.PageSize = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetPaymentNotificationStatus(v int32) *GetReleasedCustomerListRequest {
	s.PaymentNotificationStatus = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetPendingInvoiceAmountMax(v float64) *GetReleasedCustomerListRequest {
	s.PendingInvoiceAmountMax = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetPendingInvoiceAmountMin(v float64) *GetReleasedCustomerListRequest {
	s.PendingInvoiceAmountMin = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetRealName(v string) *GetReleasedCustomerListRequest {
	s.RealName = &v
	return s
}

func (s *GetReleasedCustomerListRequest) SetReportType(v int32) *GetReleasedCustomerListRequest {
	s.ReportType = &v
	return s
}

func (s *GetReleasedCustomerListRequest) Validate() error {
	return dara.Validate(s)
}
