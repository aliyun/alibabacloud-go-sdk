// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerReportListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetCustomerReportListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *GetCustomerReportListResponseBody
	GetCode() *string
	SetData(v *GetCustomerReportListResponseBodyData) *GetCustomerReportListResponseBody
	GetData() *GetCustomerReportListResponseBodyData
	SetHttpStatusCode(v int32) *GetCustomerReportListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetCustomerReportListResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetCustomerReportListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetCustomerReportListResponseBody
	GetSuccess() *bool
}

type GetCustomerReportListResponseBody struct {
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
	Data *GetCustomerReportListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s GetCustomerReportListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerReportListResponseBody) GoString() string {
	return s.String()
}

func (s *GetCustomerReportListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetCustomerReportListResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetCustomerReportListResponseBody) GetData() *GetCustomerReportListResponseBodyData {
	return s.Data
}

func (s *GetCustomerReportListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetCustomerReportListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCustomerReportListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCustomerReportListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetCustomerReportListResponseBody) SetAccessDeniedDetail(v string) *GetCustomerReportListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetCustomerReportListResponseBody) SetCode(v string) *GetCustomerReportListResponseBody {
	s.Code = &v
	return s
}

func (s *GetCustomerReportListResponseBody) SetData(v *GetCustomerReportListResponseBodyData) *GetCustomerReportListResponseBody {
	s.Data = v
	return s
}

func (s *GetCustomerReportListResponseBody) SetHttpStatusCode(v int32) *GetCustomerReportListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetCustomerReportListResponseBody) SetMessage(v string) *GetCustomerReportListResponseBody {
	s.Message = &v
	return s
}

func (s *GetCustomerReportListResponseBody) SetRequestId(v string) *GetCustomerReportListResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCustomerReportListResponseBody) SetSuccess(v bool) *GetCustomerReportListResponseBody {
	s.Success = &v
	return s
}

func (s *GetCustomerReportListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCustomerReportListResponseBodyData struct {
	// The list of records.
	List []*GetCustomerReportListResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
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

func (s GetCustomerReportListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerReportListResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCustomerReportListResponseBodyData) GetList() []*GetCustomerReportListResponseBodyDataList {
	return s.List
}

func (s *GetCustomerReportListResponseBodyData) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetCustomerReportListResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetCustomerReportListResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *GetCustomerReportListResponseBodyData) GetTotalPages() *int32 {
	return s.TotalPages
}

func (s *GetCustomerReportListResponseBodyData) SetList(v []*GetCustomerReportListResponseBodyDataList) *GetCustomerReportListResponseBodyData {
	s.List = v
	return s
}

func (s *GetCustomerReportListResponseBodyData) SetPageNum(v int32) *GetCustomerReportListResponseBodyData {
	s.PageNum = &v
	return s
}

func (s *GetCustomerReportListResponseBodyData) SetPageSize(v int32) *GetCustomerReportListResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetCustomerReportListResponseBodyData) SetTotal(v int64) *GetCustomerReportListResponseBodyData {
	s.Total = &v
	return s
}

func (s *GetCustomerReportListResponseBodyData) SetTotalPages(v int32) *GetCustomerReportListResponseBodyData {
	s.TotalPages = &v
	return s
}

func (s *GetCustomerReportListResponseBodyData) Validate() error {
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

type GetCustomerReportListResponseBodyDataList struct {
	// The application type. Valid values:
	//
	// - 1: Customer registration.
	//
	// - 2: Multi-account association.
	//
	// - 3: QR code registration.
	//
	// example:
	//
	// 1
	ApplyType *int32 `json:"ApplyType,omitempty" xml:"ApplyType,omitempty"`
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
	// - 3: Cloud and MaaS association.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The customer account.
	//
	// example:
	//
	// test_123
	CustomerAccount *string `json:"CustomerAccount,omitempty" xml:"CustomerAccount,omitempty"`
	// The account ID.
	//
	// example:
	//
	// 123456
	CustomerPk *int64 `json:"CustomerPk,omitempty" xml:"CustomerPk,omitempty"`
	// The phone number used for filing.
	//
	// example:
	//
	// 138****0000
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The name used for real-name verification.
	//
	// example:
	//
	// Zhang San
	RealName *string `json:"RealName,omitempty" xml:"RealName,omitempty"`
	// The ID of the filing record.
	//
	// example:
	//
	// 10001
	RecordId *int64 `json:"RecordId,omitempty" xml:"RecordId,omitempty"`
	// The registration time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1727789348000
	RegistrationTime *int64 `json:"RegistrationTime,omitempty" xml:"RegistrationTime,omitempty"`
	// The expiration time of the filing. The value is a millisecond timestamp. This parameter is empty for associated records.
	//
	// example:
	//
	// 1741008566000
	ReportInvalidTime *int64 `json:"ReportInvalidTime,omitempty" xml:"ReportInvalidTime,omitempty"`
	// The name of the registration.
	//
	// example:
	//
	// Zhang San customer registration
	ReportName *string `json:"ReportName,omitempty" xml:"ReportName,omitempty"`
	// The registration status. Valid values:
	//
	// - 1: Applied.
	//
	// - 2: Invalidated.
	//
	// - 3: Associated.
	//
	// - 4: Registered.
	//
	// example:
	//
	// 1
	ReportStatus *int32 `json:"ReportStatus,omitempty" xml:"ReportStatus,omitempty"`
	// The filing time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1727789348000
	ReportTime *int64 `json:"ReportTime,omitempty" xml:"ReportTime,omitempty"`
	// The registration type. Valid values:
	//
	// - 1: Purely new (for cloud association or MaaS association).
	//
	// - 2: Public pool without consumption (for cloud association) or customer with an existing account (for MaaS association).
	//
	// - 3: Public pool with consumption (for cloud association).
	//
	// example:
	//
	// 1
	SceneType *int32 `json:"SceneType,omitempty" xml:"SceneType,omitempty"`
	// The account of the submitter. This is the logon name of the Alibaba Cloud account or the RAM user account.
	//
	// example:
	//
	// test_123
	SubmittedByAccount *string `json:"SubmittedByAccount,omitempty" xml:"SubmittedByAccount,omitempty"`
	// The name of the submitter. This is the name of the RAM user. This parameter is empty if the submission is made by using the partner\"s Alibaba Cloud account.
	//
	// example:
	//
	// Zhang San
	SubmittedByName *string `json:"SubmittedByName,omitempty" xml:"SubmittedByName,omitempty"`
}

func (s GetCustomerReportListResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerReportListResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *GetCustomerReportListResponseBodyDataList) GetApplyType() *int32 {
	return s.ApplyType
}

func (s *GetCustomerReportListResponseBodyDataList) GetAssociationTime() *int64 {
	return s.AssociationTime
}

func (s *GetCustomerReportListResponseBodyDataList) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *GetCustomerReportListResponseBodyDataList) GetCustomerAccount() *string {
	return s.CustomerAccount
}

func (s *GetCustomerReportListResponseBodyDataList) GetCustomerPk() *int64 {
	return s.CustomerPk
}

func (s *GetCustomerReportListResponseBodyDataList) GetPhone() *string {
	return s.Phone
}

func (s *GetCustomerReportListResponseBodyDataList) GetRealName() *string {
	return s.RealName
}

func (s *GetCustomerReportListResponseBodyDataList) GetRecordId() *int64 {
	return s.RecordId
}

func (s *GetCustomerReportListResponseBodyDataList) GetRegistrationTime() *int64 {
	return s.RegistrationTime
}

func (s *GetCustomerReportListResponseBodyDataList) GetReportInvalidTime() *int64 {
	return s.ReportInvalidTime
}

func (s *GetCustomerReportListResponseBodyDataList) GetReportName() *string {
	return s.ReportName
}

func (s *GetCustomerReportListResponseBodyDataList) GetReportStatus() *int32 {
	return s.ReportStatus
}

func (s *GetCustomerReportListResponseBodyDataList) GetReportTime() *int64 {
	return s.ReportTime
}

func (s *GetCustomerReportListResponseBodyDataList) GetSceneType() *int32 {
	return s.SceneType
}

func (s *GetCustomerReportListResponseBodyDataList) GetSubmittedByAccount() *string {
	return s.SubmittedByAccount
}

func (s *GetCustomerReportListResponseBodyDataList) GetSubmittedByName() *string {
	return s.SubmittedByName
}

func (s *GetCustomerReportListResponseBodyDataList) SetApplyType(v int32) *GetCustomerReportListResponseBodyDataList {
	s.ApplyType = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetAssociationTime(v int64) *GetCustomerReportListResponseBodyDataList {
	s.AssociationTime = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetBusinessRelationType(v int32) *GetCustomerReportListResponseBodyDataList {
	s.BusinessRelationType = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetCustomerAccount(v string) *GetCustomerReportListResponseBodyDataList {
	s.CustomerAccount = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetCustomerPk(v int64) *GetCustomerReportListResponseBodyDataList {
	s.CustomerPk = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetPhone(v string) *GetCustomerReportListResponseBodyDataList {
	s.Phone = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetRealName(v string) *GetCustomerReportListResponseBodyDataList {
	s.RealName = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetRecordId(v int64) *GetCustomerReportListResponseBodyDataList {
	s.RecordId = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetRegistrationTime(v int64) *GetCustomerReportListResponseBodyDataList {
	s.RegistrationTime = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetReportInvalidTime(v int64) *GetCustomerReportListResponseBodyDataList {
	s.ReportInvalidTime = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetReportName(v string) *GetCustomerReportListResponseBodyDataList {
	s.ReportName = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetReportStatus(v int32) *GetCustomerReportListResponseBodyDataList {
	s.ReportStatus = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetReportTime(v int64) *GetCustomerReportListResponseBodyDataList {
	s.ReportTime = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetSceneType(v int32) *GetCustomerReportListResponseBodyDataList {
	s.SceneType = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetSubmittedByAccount(v string) *GetCustomerReportListResponseBodyDataList {
	s.SubmittedByAccount = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) SetSubmittedByName(v string) *GetCustomerReportListResponseBodyDataList {
	s.SubmittedByName = &v
	return s
}

func (s *GetCustomerReportListResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
