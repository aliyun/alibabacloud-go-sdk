// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerBasicDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetCustomerBasicDetailResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetCustomerBasicDetailResponseBody
	GetCode() *string
	SetData(v *GetCustomerBasicDetailResponseBodyData) *GetCustomerBasicDetailResponseBody
	GetData() *GetCustomerBasicDetailResponseBodyData
	SetHttpStatusCode(v int32) *GetCustomerBasicDetailResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetCustomerBasicDetailResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetCustomerBasicDetailResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetCustomerBasicDetailResponseBody
	GetSuccess() *bool
}

type GetCustomerBasicDetailResponseBody struct {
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
	// The basic details of the customer.
	Data *GetCustomerBasicDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetCustomerBasicDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerBasicDetailResponseBody) GoString() string {
	return s.String()
}

func (s *GetCustomerBasicDetailResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetCustomerBasicDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetCustomerBasicDetailResponseBody) GetData() *GetCustomerBasicDetailResponseBodyData {
	return s.Data
}

func (s *GetCustomerBasicDetailResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetCustomerBasicDetailResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCustomerBasicDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCustomerBasicDetailResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetCustomerBasicDetailResponseBody) SetAccessDeniedDetail(v string) *GetCustomerBasicDetailResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) SetCode(v string) *GetCustomerBasicDetailResponseBody {
	s.Code = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) SetData(v *GetCustomerBasicDetailResponseBodyData) *GetCustomerBasicDetailResponseBody {
	s.Data = v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) SetHttpStatusCode(v int32) *GetCustomerBasicDetailResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) SetMessage(v string) *GetCustomerBasicDetailResponseBody {
	s.Message = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) SetRequestId(v string) *GetCustomerBasicDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) SetSuccess(v bool) *GetCustomerBasicDetailResponseBody {
	s.Success = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCustomerBasicDetailResponseBodyData struct {
	// The association date. The value is a millisecond timestamp and is returned only for strong associations.
	//
	// example:
	//
	// 1727789348000
	AssociationTime *int64 `json:"AssociationTime,omitempty" xml:"AssociationTime,omitempty"`
	// The account association type. Valid values: 1: Cloud association. 2: MaaS association.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The logon name.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The customer classification. Valid values: 1: Domestic channel. 2: Partner customer. 3: Customer associated after public pool open reporting. 4: International customer. 5: Domestic direct sales. 6: Telesales. 7: Other. 8: Public pool.
	//
	// example:
	//
	// 2
	CustomerClassification *string `json:"CustomerClassification,omitempty" xml:"CustomerClassification,omitempty"`
	// The account ID (customer UID).
	//
	// example:
	//
	// 123456
	CustomerPk *int64 `json:"CustomerPk,omitempty" xml:"CustomerPk,omitempty"`
	// The transaction mode. Valid values: 1: Domestic agency. 2: Domestic payment delegation. This parameter is returned only for strong associations.
	//
	// example:
	//
	// 1
	CustomerRebateType *int32 `json:"CustomerRebateType,omitempty" xml:"CustomerRebateType,omitempty"`
	// The email address. This parameter is returned only when the association is strong and the account has a value.
	//
	// example:
	//
	// test****@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The global consumption tag. Valid values: Top customer, Key customer, Mid-tier customer, and Other customer. This parameter is returned only for cloud associations.
	//
	// example:
	//
	// Top customer
	GlobalConsumptionTag *string `json:"GlobalConsumptionTag,omitempty" xml:"GlobalConsumptionTag,omitempty"`
	// The MaaS consumption tag. Valid values: MaaS key customer and MaaS other customer. This parameter is returned only for MaaS associations.
	//
	// example:
	//
	// MaaS key customer
	MaasConsumptionTag *string `json:"MaasConsumptionTag,omitempty" xml:"MaasConsumptionTag,omitempty"`
	// The payment delegation notification status. Valid values: 0: Not pushed. 1: Pending effectiveness. 2: Effective. 3: Voided. This parameter is returned only for cloud associations.
	//
	// example:
	//
	// 2
	PaymentNotificationStatus *int32 `json:"PaymentNotificationStatus,omitempty" xml:"PaymentNotificationStatus,omitempty"`
	// The secure phone number. This parameter is returned only when the association is strong and the account has a value.
	//
	// example:
	//
	// 138****0000
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The real-name verification name.
	//
	// example:
	//
	// Zhang San
	RealName *string `json:"RealName,omitempty" xml:"RealName,omitempty"`
	// The remark. This field is not exposed externally.
	//
	// example:
	//
	// Key follow-up customer
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The report type. Valid values for cloud association: 1: Purely new. 2: Public pool without consumption. 3: Opportunity report. 4: Public pool with consumption. Valid values for MaaS association: 1: Purely new. 2: Existing account customer.
	//
	// example:
	//
	// 1
	ReportType *int32 `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
}

func (s GetCustomerBasicDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerBasicDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCustomerBasicDetailResponseBodyData) GetAssociationTime() *int64 {
	return s.AssociationTime
}

func (s *GetCustomerBasicDetailResponseBodyData) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerBasicDetailResponseBodyData) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetCustomerBasicDetailResponseBodyData) GetCustomerClassification() *string {
	return s.CustomerClassification
}

func (s *GetCustomerBasicDetailResponseBodyData) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerBasicDetailResponseBodyData) GetCustomerRebateType() *int32 {
	return s.CustomerRebateType
}

func (s *GetCustomerBasicDetailResponseBodyData) GetEmail() *string {
	return s.Email
}

func (s *GetCustomerBasicDetailResponseBodyData) GetGlobalConsumptionTag() *string {
	return s.GlobalConsumptionTag
}

func (s *GetCustomerBasicDetailResponseBodyData) GetMaasConsumptionTag() *string {
	return s.MaasConsumptionTag
}

func (s *GetCustomerBasicDetailResponseBodyData) GetPaymentNotificationStatus() *int32 {
	return s.PaymentNotificationStatus
}

func (s *GetCustomerBasicDetailResponseBodyData) GetPhone() *string {
	return s.Phone
}

func (s *GetCustomerBasicDetailResponseBodyData) GetRealName() *string {
	return s.RealName
}

func (s *GetCustomerBasicDetailResponseBodyData) GetRemark() *string {
	return s.Remark
}

func (s *GetCustomerBasicDetailResponseBodyData) GetReportType() *int32 {
	return s.ReportType
}

func (s *GetCustomerBasicDetailResponseBodyData) SetAssociationTime(v int64) *GetCustomerBasicDetailResponseBodyData {
	s.AssociationTime = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetBusinessRelationType(v int32) *GetCustomerBasicDetailResponseBodyData {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetCustomerAccount(v string) *GetCustomerBasicDetailResponseBodyData {
	s.CustomerAccount = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetCustomerClassification(v string) *GetCustomerBasicDetailResponseBodyData {
	s.CustomerClassification = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetCustomerPk(v int64) *GetCustomerBasicDetailResponseBodyData {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetCustomerRebateType(v int32) *GetCustomerBasicDetailResponseBodyData {
	s.CustomerRebateType = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetEmail(v string) *GetCustomerBasicDetailResponseBodyData {
	s.Email = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetGlobalConsumptionTag(v string) *GetCustomerBasicDetailResponseBodyData {
	s.GlobalConsumptionTag = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetMaasConsumptionTag(v string) *GetCustomerBasicDetailResponseBodyData {
	s.MaasConsumptionTag = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetPaymentNotificationStatus(v int32) *GetCustomerBasicDetailResponseBodyData {
	s.PaymentNotificationStatus = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetPhone(v string) *GetCustomerBasicDetailResponseBodyData {
	s.Phone = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetRealName(v string) *GetCustomerBasicDetailResponseBodyData {
	s.RealName = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetRemark(v string) *GetCustomerBasicDetailResponseBodyData {
	s.Remark = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) SetReportType(v int32) *GetCustomerBasicDetailResponseBodyData {
	s.ReportType = &v
	return s
}

func (s *GetCustomerBasicDetailResponseBodyData) Validate() error {
	return dara.Validate(s)
}
