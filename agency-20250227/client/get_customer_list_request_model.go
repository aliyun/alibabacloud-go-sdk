// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessRelationType(v int32) *GetCustomerListRequest
	GetBusinessRelationType() *int32
	SetCashBalanceMax(v float64) *GetCustomerListRequest
	GetCashBalanceMax() *float64
	SetCashBalanceMin(v float64) *GetCustomerListRequest
	GetCashBalanceMin() *float64
	SetCustomerAccount(v string) *GetCustomerListRequest
	GetCustomerAccount() *string
	SetCustomerClassification(v string) *GetCustomerListRequest
	GetCustomerClassification() *string
	SetCustomerPk(v int64) *GetCustomerListRequest
	GetCustomerPk() *int64
	SetCustomerRebateType(v int32) *GetCustomerListRequest
	GetCustomerRebateType() *int32
	SetGlobalConsumptionTag(v []*string) *GetCustomerListRequest
	GetGlobalConsumptionTag() []*string
	SetIsNewCustomer(v int32) *GetCustomerListRequest
	GetIsNewCustomer() *int32
	SetMaasConsumptionTag(v []*string) *GetCustomerListRequest
	GetMaasConsumptionTag() []*string
	SetMaasLibraryType(v int32) *GetCustomerListRequest
	GetMaasLibraryType() *int32
	SetPageNum(v int32) *GetCustomerListRequest
	GetPageNum() *int32
	SetPageSize(v int32) *GetCustomerListRequest
	GetPageSize() *int32
	SetPaymentNotificationStatus(v int32) *GetCustomerListRequest
	GetPaymentNotificationStatus() *int32
	SetPendingInvoiceAmountMax(v float64) *GetCustomerListRequest
	GetPendingInvoiceAmountMax() *float64
	SetPendingInvoiceAmountMin(v float64) *GetCustomerListRequest
	GetPendingInvoiceAmountMin() *float64
	SetPlanReleaseDateEnd(v int64) *GetCustomerListRequest
	GetPlanReleaseDateEnd() *int64
	SetPlanReleaseDateStart(v int64) *GetCustomerListRequest
	GetPlanReleaseDateStart() *int64
	SetPlanReleaseReason(v int32) *GetCustomerListRequest
	GetPlanReleaseReason() *int32
	SetRealName(v string) *GetCustomerListRequest
	GetRealName() *string
	SetReportType(v int32) *GetCustomerListRequest
	GetReportType() *int32
}

type GetCustomerListRequest struct {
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
	GlobalConsumptionTag []*string `json:"GlobalConsumptionTag,omitempty" xml:"GlobalConsumptionTag,omitempty" type:"Repeated"`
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
	MaasConsumptionTag []*string `json:"MaasConsumptionTag,omitempty" xml:"MaasConsumptionTag,omitempty" type:"Repeated"`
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

func (s GetCustomerListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerListRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerListRequest) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerListRequest) GetCashBalanceMax() *float64 {
	return s.CashBalanceMax
}

func (s *GetCustomerListRequest) GetCashBalanceMin() *float64 {
	return s.CashBalanceMin
}

func (s *GetCustomerListRequest) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetCustomerListRequest) GetCustomerClassification() *string {
	return s.CustomerClassification
}

func (s *GetCustomerListRequest) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerListRequest) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetCustomerListRequest) GetGlobalConsumptionTag() []*string {
	return s.GlobalConsumptionTag
}

func (s *GetCustomerListRequest) GetIsNewCustomer() *int32 {
	return s.IsNewCustomer
}

func (s *GetCustomerListRequest) GetMaasConsumptionTag() []*string {
	return s.MaasConsumptionTag
}

func (s *GetCustomerListRequest) GetMaasLibraryType() *int32 {
	return s.MaasLibraryType
}

func (s *GetCustomerListRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetCustomerListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetCustomerListRequest) GetPaymentNotificationStatus() *int32 {
	return s.PaymentNotificationStatus
}

func (s *GetCustomerListRequest) GetPendingInvoiceAmountMax() *float64 {
	return s.PendingInvoiceAmountMax
}

func (s *GetCustomerListRequest) GetPendingInvoiceAmountMin() *float64 {
	return s.PendingInvoiceAmountMin
}

func (s *GetCustomerListRequest) GetPlanReleaseDateEnd() *int64 {
	return s.PlanReleaseDateEnd
}

func (s *GetCustomerListRequest) GetPlanReleaseDateStart() *int64 {
	return s.PlanReleaseDateStart
}

func (s *GetCustomerListRequest) GetPlanReleaseReason() *int32 {
	return s.PlanReleaseReason
}

func (s *GetCustomerListRequest) GetRealName() *string {
	return s.RealName
}

func (s *GetCustomerListRequest) GetReportType() *int32 {
	return s.ReportType
}

func (s *GetCustomerListRequest) SetBusinessRelationType(v int32) *GetCustomerListRequest {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerListRequest) SetCashBalanceMax(v float64) *GetCustomerListRequest {
	s.CashBalanceMax = &v
	return s
}

func (s *GetCustomerListRequest) SetCashBalanceMin(v float64) *GetCustomerListRequest {
	s.CashBalanceMin = &v
	return s
}

func (s *GetCustomerListRequest) SetCustomerAccount(v string) *GetCustomerListRequest {
	s.CustomerAccount = &v
	return s
}

func (s *GetCustomerListRequest) SetCustomerClassification(v string) *GetCustomerListRequest {
	s.CustomerClassification = &v
	return s
}

func (s *GetCustomerListRequest) SetCustomerPk(v int64) *GetCustomerListRequest {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerListRequest) SetCustomerRebateType(v int32) *GetCustomerListRequest {
	s.CustomerRebateType = &v
	return s
}

func (s *GetCustomerListRequest) SetGlobalConsumptionTag(v []*string) *GetCustomerListRequest {
	s.GlobalConsumptionTag = v
	return s
}

func (s *GetCustomerListRequest) SetIsNewCustomer(v int32) *GetCustomerListRequest {
	s.IsNewCustomer = &v
	return s
}

func (s *GetCustomerListRequest) SetMaasConsumptionTag(v []*string) *GetCustomerListRequest {
	s.MaasConsumptionTag = v
	return s
}

func (s *GetCustomerListRequest) SetMaasLibraryType(v int32) *GetCustomerListRequest {
	s.MaasLibraryType = &v
	return s
}

func (s *GetCustomerListRequest) SetPageNum(v int32) *GetCustomerListRequest {
	s.PageNum = &v
	return s
}

func (s *GetCustomerListRequest) SetPageSize(v int32) *GetCustomerListRequest {
	s.PageSize = &v
	return s
}

func (s *GetCustomerListRequest) SetPaymentNotificationStatus(v int32) *GetCustomerListRequest {
	s.PaymentNotificationStatus = &v
	return s
}

func (s *GetCustomerListRequest) SetPendingInvoiceAmountMax(v float64) *GetCustomerListRequest {
	s.PendingInvoiceAmountMax = &v
	return s
}

func (s *GetCustomerListRequest) SetPendingInvoiceAmountMin(v float64) *GetCustomerListRequest {
	s.PendingInvoiceAmountMin = &v
	return s
}

func (s *GetCustomerListRequest) SetPlanReleaseDateEnd(v int64) *GetCustomerListRequest {
	s.PlanReleaseDateEnd = &v
	return s
}

func (s *GetCustomerListRequest) SetPlanReleaseDateStart(v int64) *GetCustomerListRequest {
	s.PlanReleaseDateStart = &v
	return s
}

func (s *GetCustomerListRequest) SetPlanReleaseReason(v int32) *GetCustomerListRequest {
	s.PlanReleaseReason = &v
	return s
}

func (s *GetCustomerListRequest) SetRealName(v string) *GetCustomerListRequest {
	s.RealName = &v
	return s
}

func (s *GetCustomerListRequest) SetReportType(v int32) *GetCustomerListRequest {
	s.ReportType = &v
	return s
}

func (s *GetCustomerListRequest) Validate() error {
	return dara.Validate(s)
}
