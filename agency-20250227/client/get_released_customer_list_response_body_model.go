// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReleasedCustomerListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetReleasedCustomerListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetReleasedCustomerListResponseBody
	GetCode() *string
	SetData(v *GetReleasedCustomerListResponseBodyData) *GetReleasedCustomerListResponseBody
	GetData() *GetReleasedCustomerListResponseBodyData
	SetHttpStatusCode(v int32) *GetReleasedCustomerListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetReleasedCustomerListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetReleasedCustomerListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetReleasedCustomerListResponseBody
	GetSuccess() *bool
}

type GetReleasedCustomerListResponseBody struct {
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
	Data *GetReleasedCustomerListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetReleasedCustomerListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetReleasedCustomerListResponseBody) GoString() string {
	return s.String()
}

func (s *GetReleasedCustomerListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetReleasedCustomerListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetReleasedCustomerListResponseBody) GetData() *GetReleasedCustomerListResponseBodyData {
	return s.Data
}

func (s *GetReleasedCustomerListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetReleasedCustomerListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetReleasedCustomerListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetReleasedCustomerListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetReleasedCustomerListResponseBody) SetAccessDeniedDetail(v string) *GetReleasedCustomerListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetReleasedCustomerListResponseBody) SetCode(v string) *GetReleasedCustomerListResponseBody {
	s.Code = &v
	return s
}

func (s *GetReleasedCustomerListResponseBody) SetData(v *GetReleasedCustomerListResponseBodyData) *GetReleasedCustomerListResponseBody {
	s.Data = v
	return s
}

func (s *GetReleasedCustomerListResponseBody) SetHttpStatusCode(v int32) *GetReleasedCustomerListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetReleasedCustomerListResponseBody) SetMessage(v string) *GetReleasedCustomerListResponseBody {
	s.Message = &v
	return s
}

func (s *GetReleasedCustomerListResponseBody) SetRequestId(v string) *GetReleasedCustomerListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetReleasedCustomerListResponseBody) SetSuccess(v bool) *GetReleasedCustomerListResponseBody {
	s.Success = &v
	return s
}

func (s *GetReleasedCustomerListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetReleasedCustomerListResponseBodyData struct {
	// The list of records.
	List []*GetReleasedCustomerListResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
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
	// 50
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
	// 2
	TotalPages *int32 `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s GetReleasedCustomerListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetReleasedCustomerListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetReleasedCustomerListResponseBodyData) GetList() []*GetReleasedCustomerListResponseBodyDataList {
	return s.List
}

func (s *GetReleasedCustomerListResponseBodyData) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetReleasedCustomerListResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetReleasedCustomerListResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *GetReleasedCustomerListResponseBodyData) GetTotalPages() *int32 {
	return s.TotalPages
}

func (s *GetReleasedCustomerListResponseBodyData) SetList(v []*GetReleasedCustomerListResponseBodyDataList) *GetReleasedCustomerListResponseBodyData {
	s.List = v
	return s
}

func (s *GetReleasedCustomerListResponseBodyData) SetPageNum(v int32) *GetReleasedCustomerListResponseBodyData {
	s.PageNum = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyData) SetPageSize(v int32) *GetReleasedCustomerListResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyData) SetTotal(v int64) *GetReleasedCustomerListResponseBodyData {
	s.Total = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyData) SetTotalPages(v int32) *GetReleasedCustomerListResponseBodyData {
	s.TotalPages = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyData) Validate() error {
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

type GetReleasedCustomerListResponseBodyDataList struct {
	// The actual release time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1741008566000
	ActualReleaseDate *int64 `json:"ActualReleaseDate,omitempty" xml:"ActualReleaseDate,omitempty"`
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
	// The customer account.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The customer classification at the time of release. Valid values:
	//
	// - 1: Domestic channel.
	//
	// - 2: Partner customer.
	//
	// - 3: Customer associated after public pool open registration.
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
	// The snapshot of the follow-up employee accounts. Multiple accounts are separated by commas.
	//
	// example:
	//
	// 12345678,87654321
	FollowUpAccountNames *string `json:"FollowUpAccountNames,omitempty" xml:"FollowUpAccountNames,omitempty"`
	// The payment delegation notification status. This parameter is empty for MaaS associations. Valid values:
	//
	// - 0: Not pushed.
	//
	// - 1: Pending effectiveness.
	//
	// - 2: Effective.
	//
	// - 3: Voided.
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

func (s GetReleasedCustomerListResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s GetReleasedCustomerListResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetActualReleaseDate() *int64 {
	return s.ActualReleaseDate
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetActualReleaseReason() *int32 {
	return s.ActualReleaseReason
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetAssociationTime() *int64 {
	return s.AssociationTime
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetCashBalance() *string {
	return s.CashBalance
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetCustomerClassification() *string {
	return s.CustomerClassification
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetFollowUpAccountNames() *string {
	return s.FollowUpAccountNames
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetPaymentNotificationStatus() *int32 {
	return s.PaymentNotificationStatus
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetPendingInvoiceAmount() *string {
	return s.PendingInvoiceAmount
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetRealName() *string {
	return s.RealName
}

func (s *GetReleasedCustomerListResponseBodyDataList) GetReportType() *int32 {
	return s.ReportType
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetActualReleaseDate(v int64) *GetReleasedCustomerListResponseBodyDataList {
	s.ActualReleaseDate = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetActualReleaseReason(v int32) *GetReleasedCustomerListResponseBodyDataList {
	s.ActualReleaseReason = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetAssociationTime(v int64) *GetReleasedCustomerListResponseBodyDataList {
	s.AssociationTime = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetBusinessRelationType(v int32) *GetReleasedCustomerListResponseBodyDataList {
	s.BusinessRelationType = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetCashBalance(v string) *GetReleasedCustomerListResponseBodyDataList {
	s.CashBalance = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetCustomerAccount(v string) *GetReleasedCustomerListResponseBodyDataList {
	s.CustomerAccount = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetCustomerClassification(v string) *GetReleasedCustomerListResponseBodyDataList {
	s.CustomerClassification = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetCustomerPk(v int64) *GetReleasedCustomerListResponseBodyDataList {
	s.CustomerPk = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetCustomerRebateType(v int32) *GetReleasedCustomerListResponseBodyDataList {
	s.CustomerRebateType = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetFollowUpAccountNames(v string) *GetReleasedCustomerListResponseBodyDataList {
	s.FollowUpAccountNames = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetPaymentNotificationStatus(v int32) *GetReleasedCustomerListResponseBodyDataList {
	s.PaymentNotificationStatus = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetPendingInvoiceAmount(v string) *GetReleasedCustomerListResponseBodyDataList {
	s.PendingInvoiceAmount = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetRealName(v string) *GetReleasedCustomerListResponseBodyDataList {
	s.RealName = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) SetReportType(v int32) *GetReleasedCustomerListResponseBodyDataList {
	s.ReportType = &v
	return s
}

func (s *GetReleasedCustomerListResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
