// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetCustomerListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetCustomerListResponseBody
	GetCode() *string
	SetData(v *GetCustomerListResponseBodyData) *GetCustomerListResponseBody
	GetData() *GetCustomerListResponseBodyData
	SetHttpStatusCode(v int32) *GetCustomerListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetCustomerListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetCustomerListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetCustomerListResponseBody
	GetSuccess() *bool
}

type GetCustomerListResponseBody struct {
	// The details of the RAM permission denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The result code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated data.
	Data *GetCustomerListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code. This parameter is returned when permission verification fails.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 2103a30617045934095083027d88c5
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetCustomerListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerListResponseBody) GoString() string {
	return s.String()
}

func (s *GetCustomerListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetCustomerListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetCustomerListResponseBody) GetData() *GetCustomerListResponseBodyData {
	return s.Data
}

func (s *GetCustomerListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetCustomerListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCustomerListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCustomerListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetCustomerListResponseBody) SetAccessDeniedDetail(v string) *GetCustomerListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetCustomerListResponseBody) SetCode(v string) *GetCustomerListResponseBody {
	s.Code = &v
	return s
}

func (s *GetCustomerListResponseBody) SetData(v *GetCustomerListResponseBodyData) *GetCustomerListResponseBody {
	s.Data = v
	return s
}

func (s *GetCustomerListResponseBody) SetHttpStatusCode(v int32) *GetCustomerListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetCustomerListResponseBody) SetMessage(v string) *GetCustomerListResponseBody {
	s.Message = &v
	return s
}

func (s *GetCustomerListResponseBody) SetRequestId(v string) *GetCustomerListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCustomerListResponseBody) SetSuccess(v bool) *GetCustomerListResponseBody {
	s.Success = &v
	return s
}

func (s *GetCustomerListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCustomerListResponseBodyData struct {
	// The list of records.
	List []*GetCustomerListResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of records per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 100
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 10
	TotalPages *int32 `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s GetCustomerListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCustomerListResponseBodyData) GetList() []*GetCustomerListResponseBodyDataList {
	return s.List
}

func (s *GetCustomerListResponseBodyData) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetCustomerListResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetCustomerListResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *GetCustomerListResponseBodyData) GetTotalPages() *int32 {
	return s.TotalPages
}

func (s *GetCustomerListResponseBodyData) SetList(v []*GetCustomerListResponseBodyDataList) *GetCustomerListResponseBodyData {
	s.List = v
	return s
}

func (s *GetCustomerListResponseBodyData) SetPageNum(v int32) *GetCustomerListResponseBodyData {
	s.PageNum = &v
	return s
}

func (s *GetCustomerListResponseBodyData) SetPageSize(v int32) *GetCustomerListResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetCustomerListResponseBodyData) SetTotal(v int64) *GetCustomerListResponseBodyData {
	s.Total = &v
	return s
}

func (s *GetCustomerListResponseBodyData) SetTotalPages(v int32) *GetCustomerListResponseBodyData {
	s.TotalPages = &v
	return s
}

func (s *GetCustomerListResponseBodyData) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetCustomerListResponseBodyDataList struct {
	// The association time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1727789348000
	AssociationTime *int64 `json:"AssociationTime,omitempty" xml:"AssociationTime,omitempty"`
	// The account association type. Valid values:
	//
	// - 1: Cloud association.
	//
	// - 2: MaaS association.
	//
	// For customers with both associations, two rows with the same UID may be returned.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The cash balance of the account. The value is a string with two decimal places.
	//
	// example:
	//
	// 1000.00
	CashBalance *string `json:"CashBalance,omitempty" xml:"CashBalance,omitempty"`
	// The consumption amount in the current month. The value is a string with two decimal places. This parameter is empty for non-cloud associations.
	//
	// example:
	//
	// 1000.00
	CurrentMonthConsumptionAmount *string `json:"CurrentMonthConsumptionAmount,omitempty" xml:"CurrentMonthConsumptionAmount,omitempty"`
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
	// - 3: Customer associated after public pool open reporting.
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
	// The account ID.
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
	// The accounts of the staff members who follow up with the customer. Multiple accounts are separated by commas.
	//
	// example:
	//
	// 12345678,87654321
	FollowUpAccountNames *string `json:"FollowUpAccountNames,omitempty" xml:"FollowUpAccountNames,omitempty"`
	// The global consumption tag. Valid values: top customer, key customer, mid-tier customer, and other customer. This parameter is empty for non-cloud associations.
	//
	// example:
	//
	// 头部客户
	GlobalConsumptionTag *string `json:"GlobalConsumptionTag,omitempty" xml:"GlobalConsumptionTag,omitempty"`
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
	// The MaaS consumption tag. Valid values: MaaS key customer and MaaS other customer. This parameter has a value only for MaaS associations.
	//
	// example:
	//
	// MaaS重点客户
	MaasConsumptionTag *string `json:"MaasConsumptionTag,omitempty" xml:"MaasConsumptionTag,omitempty"`
	// The pool type. Valid values:
	//
	// - 1: Dynamic pool. Occupies a quota slot for the job. If the consumption target is met within 30 days after the partner and the customer associate, the customer is transferred to the locked pool and the quota slot is released.
	//
	// - 2: Locked pool. Has no quota limit. If the consumption target is not met for 60 consecutive days, the system will dissociate the customer through Automatic deactivation.
	//
	// example:
	//
	// 1
	MaasLibraryType *int32 `json:"MaasLibraryType,omitempty" xml:"MaasLibraryType,omitempty"`
	// The payment-on-behalf notification status. Valid values:
	//
	// - 0: Not pushed.
	//
	// - 1: Pending to take effect.
	//
	// - 2: In effect.
	//
	// - 3: Voided.
	//
	// This parameter is empty for MaaS associations.
	//
	// example:
	//
	// 2
	PaymentNotificationStatus *int32 `json:"PaymentNotificationStatus,omitempty" xml:"PaymentNotificationStatus,omitempty"`
	// The pending invoice amount. The value is a string with two decimal places.
	//
	// example:
	//
	// 1000.00
	PendingInvoiceAmount *string `json:"PendingInvoiceAmount,omitempty" xml:"PendingInvoiceAmount,omitempty"`
	// The planned release time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1741008566000
	PlanReleaseDate *int64 `json:"PlanReleaseDate,omitempty" xml:"PlanReleaseDate,omitempty"`
	// The reason for the planned release. Valid values:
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
	// The consumption amount in the previous month. The value is a string with two decimal places. This parameter is empty for non-cloud associations.
	//
	// example:
	//
	// 1000.00
	PreviousMonthConsumptionAmount *string `json:"PreviousMonthConsumptionAmount,omitempty" xml:"PreviousMonthConsumptionAmount,omitempty"`
	// The real name used for identity verification.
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
	// For MaaS associations, valid values are:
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

func (s GetCustomerListResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerListResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *GetCustomerListResponseBodyDataList) GetAssociationTime() *int64 {
	return s.AssociationTime
}

func (s *GetCustomerListResponseBodyDataList) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerListResponseBodyDataList) GetCashBalance() *string {
	return s.CashBalance
}

func (s *GetCustomerListResponseBodyDataList) GetCurrentMonthConsumptionAmount() *string {
	return s.CurrentMonthConsumptionAmount
}

func (s *GetCustomerListResponseBodyDataList) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetCustomerListResponseBodyDataList) GetCustomerClassification() *string {
	return s.CustomerClassification
}

func (s *GetCustomerListResponseBodyDataList) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerListResponseBodyDataList) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetCustomerListResponseBodyDataList) GetFollowUpAccountNames() *string {
	return s.FollowUpAccountNames
}

func (s *GetCustomerListResponseBodyDataList) GetGlobalConsumptionTag() *string {
	return s.GlobalConsumptionTag
}

func (s *GetCustomerListResponseBodyDataList) GetIsNewCustomer() *int32 {
	return s.IsNewCustomer
}

func (s *GetCustomerListResponseBodyDataList) GetMaasConsumptionTag() *string {
	return s.MaasConsumptionTag
}

func (s *GetCustomerListResponseBodyDataList) GetMaasLibraryType() *int32 {
	return s.MaasLibraryType
}

func (s *GetCustomerListResponseBodyDataList) GetPaymentNotificationStatus() *int32 {
	return s.PaymentNotificationStatus
}

func (s *GetCustomerListResponseBodyDataList) GetPendingInvoiceAmount() *string {
	return s.PendingInvoiceAmount
}

func (s *GetCustomerListResponseBodyDataList) GetPlanReleaseDate() *int64 {
	return s.PlanReleaseDate
}

func (s *GetCustomerListResponseBodyDataList) GetPlanReleaseReason() *int32 {
	return s.PlanReleaseReason
}

func (s *GetCustomerListResponseBodyDataList) GetPreviousMonthConsumptionAmount() *string {
	return s.PreviousMonthConsumptionAmount
}

func (s *GetCustomerListResponseBodyDataList) GetRealName() *string {
	return s.RealName
}

func (s *GetCustomerListResponseBodyDataList) GetReportType() *int32 {
	return s.ReportType
}

func (s *GetCustomerListResponseBodyDataList) SetAssociationTime(v int64) *GetCustomerListResponseBodyDataList {
	s.AssociationTime = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetBusinessRelationType(v int32) *GetCustomerListResponseBodyDataList {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetCashBalance(v string) *GetCustomerListResponseBodyDataList {
	s.CashBalance = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetCurrentMonthConsumptionAmount(v string) *GetCustomerListResponseBodyDataList {
	s.CurrentMonthConsumptionAmount = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetCustomerAccount(v string) *GetCustomerListResponseBodyDataList {
	s.CustomerAccount = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetCustomerClassification(v string) *GetCustomerListResponseBodyDataList {
	s.CustomerClassification = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetCustomerPk(v int64) *GetCustomerListResponseBodyDataList {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetCustomerRebateType(v int32) *GetCustomerListResponseBodyDataList {
	s.CustomerRebateType = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetFollowUpAccountNames(v string) *GetCustomerListResponseBodyDataList {
	s.FollowUpAccountNames = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetGlobalConsumptionTag(v string) *GetCustomerListResponseBodyDataList {
	s.GlobalConsumptionTag = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetIsNewCustomer(v int32) *GetCustomerListResponseBodyDataList {
	s.IsNewCustomer = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetMaasConsumptionTag(v string) *GetCustomerListResponseBodyDataList {
	s.MaasConsumptionTag = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetMaasLibraryType(v int32) *GetCustomerListResponseBodyDataList {
	s.MaasLibraryType = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetPaymentNotificationStatus(v int32) *GetCustomerListResponseBodyDataList {
	s.PaymentNotificationStatus = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetPendingInvoiceAmount(v string) *GetCustomerListResponseBodyDataList {
	s.PendingInvoiceAmount = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetPlanReleaseDate(v int64) *GetCustomerListResponseBodyDataList {
	s.PlanReleaseDate = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetPlanReleaseReason(v int32) *GetCustomerListResponseBodyDataList {
	s.PlanReleaseReason = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetPreviousMonthConsumptionAmount(v string) *GetCustomerListResponseBodyDataList {
	s.PreviousMonthConsumptionAmount = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetRealName(v string) *GetCustomerListResponseBodyDataList {
	s.RealName = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) SetReportType(v int32) *GetCustomerListResponseBodyDataList {
	s.ReportType = &v
	return s
}

func (s *GetCustomerListResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
