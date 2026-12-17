// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerListShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessRelationType(v int32) *GetCustomerListShrinkRequest
	GetBusinessRelationType() *int32
	SetCashBalanceMax(v float64) *GetCustomerListShrinkRequest
	GetCashBalanceMax() *float64
	SetCashBalanceMin(v float64) *GetCustomerListShrinkRequest
	GetCashBalanceMin() *float64
	SetCustomerAccount(v string) *GetCustomerListShrinkRequest
	GetCustomerAccount() *string
	SetCustomerClassification(v string) *GetCustomerListShrinkRequest
	GetCustomerClassification() *string
	SetCustomerPk(v int64) *GetCustomerListShrinkRequest
	GetCustomerPk() *int64
	SetCustomerRebateType(v int32) *GetCustomerListShrinkRequest
	GetCustomerRebateType() *int32
	SetGlobalConsumptionTagShrink(v string) *GetCustomerListShrinkRequest
	GetGlobalConsumptionTagShrink() *string
	SetIsNewCustomer(v int32) *GetCustomerListShrinkRequest
	GetIsNewCustomer() *int32
	SetMaasConsumptionTagShrink(v string) *GetCustomerListShrinkRequest
	GetMaasConsumptionTagShrink() *string
	SetMaasLibraryType(v int32) *GetCustomerListShrinkRequest
	GetMaasLibraryType() *int32
	SetPageNum(v int32) *GetCustomerListShrinkRequest
	GetPageNum() *int32
	SetPageSize(v int32) *GetCustomerListShrinkRequest
	GetPageSize() *int32
	SetPaymentNotificationStatus(v int32) *GetCustomerListShrinkRequest
	GetPaymentNotificationStatus() *int32
	SetPendingInvoiceAmountMax(v float64) *GetCustomerListShrinkRequest
	GetPendingInvoiceAmountMax() *float64
	SetPendingInvoiceAmountMin(v float64) *GetCustomerListShrinkRequest
	GetPendingInvoiceAmountMin() *float64
	SetPlanReleaseDateEnd(v int64) *GetCustomerListShrinkRequest
	GetPlanReleaseDateEnd() *int64
	SetPlanReleaseDateStart(v int64) *GetCustomerListShrinkRequest
	GetPlanReleaseDateStart() *int64
	SetPlanReleaseReason(v int32) *GetCustomerListShrinkRequest
	GetPlanReleaseReason() *int32
	SetRealName(v string) *GetCustomerListShrinkRequest
	GetRealName() *string
	SetReportType(v int32) *GetCustomerListShrinkRequest
	GetReportType() *int32
}

type GetCustomerListShrinkRequest struct {
	// The account association type. Valid values:
	//
	// - 3: Cloud association only.
	//
	// - 4: MaaS association only.
	//
	// - 5: Dual association.
	//
	// example:
	//
	// 3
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
	// The customer classification. This is mainly used to determine partner performance and commission calculations. Valid values:
	//
	// - 1: Domestic channel.
	//
	// - 2: Partner customer.
	//
	// - 3: Customer associated after public pool open report.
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
	// The account ID of the customer.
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
	// The global consumption tags. Multiple values are supported. Pass the Chinese tags. Valid values: 头部客户, 重点客户, 腰部客户, and 其他客户.
	GlobalConsumptionTagShrink *string `json:"GlobalConsumptionTag,omitempty" xml:"GlobalConsumptionTag,omitempty"`
	// Specifies whether the customer is a new customer. Valid values:
	//
	// - 0: Not a new customer.
	//
	// - 1: New customer.
	//
	// example:
	//
	// 1
	IsNewCustomer *int32 `json:"IsNewCustomer,omitempty" xml:"IsNewCustomer,omitempty"`
	// The MaaS consumption tags. Multiple values are supported. Pass the Chinese tags. Valid values: MaaS重点 and MaaS其他.
	MaasConsumptionTagShrink *string `json:"MaasConsumptionTag,omitempty" xml:"MaasConsumptionTag,omitempty"`
	// The library to which you associate the MaaS customer. Valid values:
	//
	// - 1: Dynamic library. Occupies a capacity slot for job personnel. If the consumption reaches the standard within 30 days after you associate the customer, the customer is transferred to the locked library and the capacity slot is released.
	//
	// - 2: Locked library. Has no capacity limit. If the consumption fails to reach the standard for 60 consecutive days, the customer is automatically dissociated.
	//
	// example:
	//
	// 1
	MaasLibraryType *int32 `json:"MaasLibraryType,omitempty" xml:"MaasLibraryType,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 20.
	//
	// example:
	//
	// 10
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
	// The end time of the planned release. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1741008566000
	PlanReleaseDateEnd *int64 `json:"PlanReleaseDateEnd,omitempty" xml:"PlanReleaseDateEnd,omitempty"`
	// The start time of the planned release. The value is a millisecond timestamp and cannot be later than the end time.
	//
	// example:
	//
	// 1727789348000
	PlanReleaseDateStart *int64 `json:"PlanReleaseDateStart,omitempty" xml:"PlanReleaseDateStart,omitempty"`
	// The planned release reason. Valid values:
	//
	// - 2: No consumption for 60 days.
	//
	// - 3: No consumption in the last 12 months.
	//
	// - 4: No consumption for 90 days.
	//
	// - 5: Consumption did not reach 10,000 CNY within 12 months of association.
	//
	// - 6: Distribution relationship unbound through a ticket.
	//
	// - 7: Customer account closed.
	//
	// - 10: MaaS association consumption did not reach the standard within 30 days.
	//
	// - 11: MaaS association consumption did not reach the standard within 60 days.
	//
	// example:
	//
	// 2
	PlanReleaseReason *int32 `json:"PlanReleaseReason,omitempty" xml:"PlanReleaseReason,omitempty"`
	// The real-name authentication name.
	//
	// example:
	//
	// John Doe
	RealName *string `json:"RealName,omitempty" xml:"RealName,omitempty"`
	// The report type. Valid values:
	//
	// - 1: Purely new.
	//
	// - 2: Public pool without consumption.
	//
	// - 3: Opportunity report.
	//
	// - 4: Public pool with consumption.
	//
	// For MaaS associations, the valid values are:
	//
	// - 1: Purely new.
	//
	// - 2: Existing account customer.
	//
	// example:
	//
	// 1
	ReportType *int32 `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
}

func (s GetCustomerListShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerListShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerListShrinkRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerListShrinkRequest) GetCashBalanceMax() *float64 {
	return s.CashBalanceMax
}

func (s *GetCustomerListShrinkRequest) GetCashBalanceMin() *float64 {
	return s.CashBalanceMin
}

func (s *GetCustomerListShrinkRequest) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetCustomerListShrinkRequest) GetCustomerClassification() *string {
	return s.CustomerClassification
}

func (s *GetCustomerListShrinkRequest) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerListShrinkRequest) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetCustomerListShrinkRequest) GetGlobalConsumptionTagShrink() *string {
	return s.GlobalConsumptionTagShrink
}

func (s *GetCustomerListShrinkRequest) GetIsNewCustomer() *int32 {
	return s.IsNewCustomer
}

func (s *GetCustomerListShrinkRequest) GetMaasConsumptionTagShrink() *string {
	return s.MaasConsumptionTagShrink
}

func (s *GetCustomerListShrinkRequest) GetMaasLibraryType() *int32 {
	return s.MaasLibraryType
}

func (s *GetCustomerListShrinkRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetCustomerListShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetCustomerListShrinkRequest) GetPaymentNotificationStatus() *int32 {
	return s.PaymentNotificationStatus
}

func (s *GetCustomerListShrinkRequest) GetPendingInvoiceAmountMax() *float64 {
	return s.PendingInvoiceAmountMax
}

func (s *GetCustomerListShrinkRequest) GetPendingInvoiceAmountMin() *float64 {
	return s.PendingInvoiceAmountMin
}

func (s *GetCustomerListShrinkRequest) GetPlanReleaseDateEnd() *int64 {
	return s.PlanReleaseDateEnd
}

func (s *GetCustomerListShrinkRequest) GetPlanReleaseDateStart() *int64 {
	return s.PlanReleaseDateStart
}

func (s *GetCustomerListShrinkRequest) GetPlanReleaseReason() *int32 {
	return s.PlanReleaseReason
}

func (s *GetCustomerListShrinkRequest) GetRealName() *string {
	return s.RealName
}

func (s *GetCustomerListShrinkRequest) GetReportType() *int32 {
	return s.ReportType
}

func (s *GetCustomerListShrinkRequest) SetBusinessRelationType(v int32) *GetCustomerListShrinkRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetCashBalanceMax(v float64) *GetCustomerListShrinkRequest {
	s.CashBalanceMax = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetCashBalanceMin(v float64) *GetCustomerListShrinkRequest {
	s.CashBalanceMin = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetCustomerAccount(v string) *GetCustomerListShrinkRequest {
	s.CustomerAccount = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetCustomerClassification(v string) *GetCustomerListShrinkRequest {
	s.CustomerClassification = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetCustomerPk(v int64) *GetCustomerListShrinkRequest {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetCustomerRebateType(v int32) *GetCustomerListShrinkRequest {
	s.CustomerRebateType = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetGlobalConsumptionTagShrink(v string) *GetCustomerListShrinkRequest {
	s.GlobalConsumptionTagShrink = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetIsNewCustomer(v int32) *GetCustomerListShrinkRequest {
	s.IsNewCustomer = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetMaasConsumptionTagShrink(v string) *GetCustomerListShrinkRequest {
	s.MaasConsumptionTagShrink = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetMaasLibraryType(v int32) *GetCustomerListShrinkRequest {
	s.MaasLibraryType = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPageNum(v int32) *GetCustomerListShrinkRequest {
	s.PageNum = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPageSize(v int32) *GetCustomerListShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPaymentNotificationStatus(v int32) *GetCustomerListShrinkRequest {
	s.PaymentNotificationStatus = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPendingInvoiceAmountMax(v float64) *GetCustomerListShrinkRequest {
	s.PendingInvoiceAmountMax = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPendingInvoiceAmountMin(v float64) *GetCustomerListShrinkRequest {
	s.PendingInvoiceAmountMin = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPlanReleaseDateEnd(v int64) *GetCustomerListShrinkRequest {
	s.PlanReleaseDateEnd = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPlanReleaseDateStart(v int64) *GetCustomerListShrinkRequest {
	s.PlanReleaseDateStart = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetPlanReleaseReason(v int32) *GetCustomerListShrinkRequest {
	s.PlanReleaseReason = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetRealName(v string) *GetCustomerListShrinkRequest {
	s.RealName = &v
	return s
}

func (s *GetCustomerListShrinkRequest) SetReportType(v int32) *GetCustomerListShrinkRequest {
	s.ReportType = &v
	return s
}

func (s *GetCustomerListShrinkRequest) Validate() error {
	return dara.Validate(s)
}
