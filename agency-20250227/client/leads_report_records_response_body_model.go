// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsReportRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *LeadsReportRecordsResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *LeadsReportRecordsResponseBody
	GetCode() *string
	SetData(v *LeadsReportRecordsResponseBodyData) *LeadsReportRecordsResponseBody
	GetData() *LeadsReportRecordsResponseBodyData
	SetHttpStatusCode(v int32) *LeadsReportRecordsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *LeadsReportRecordsResponseBody
	GetMessage() *string
	SetMsg(v string) *LeadsReportRecordsResponseBody
	GetMsg() *string
	SetRequestId(v string) *LeadsReportRecordsResponseBody
	GetRequestId() *string
}

type LeadsReportRecordsResponseBody struct {
	// The details about the access denial when the RAM user does not have the required permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the returned result. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// {}
	Data *LeadsReportRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The prompt message.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The prompt message.
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A17600-7205-5CCF-90FE-6C8CA3064A22
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s LeadsReportRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LeadsReportRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *LeadsReportRecordsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsReportRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *LeadsReportRecordsResponseBody) GetData() *LeadsReportRecordsResponseBodyData {
	return s.Data
}

func (s *LeadsReportRecordsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsReportRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *LeadsReportRecordsResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *LeadsReportRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsReportRecordsResponseBody) SetAccessDeniedDetail(v string) *LeadsReportRecordsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsReportRecordsResponseBody) SetCode(v string) *LeadsReportRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *LeadsReportRecordsResponseBody) SetData(v *LeadsReportRecordsResponseBodyData) *LeadsReportRecordsResponseBody {
	s.Data = v
	return s
}

func (s *LeadsReportRecordsResponseBody) SetHttpStatusCode(v int32) *LeadsReportRecordsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsReportRecordsResponseBody) SetMessage(v string) *LeadsReportRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *LeadsReportRecordsResponseBody) SetMsg(v string) *LeadsReportRecordsResponseBody {
	s.Msg = &v
	return s
}

func (s *LeadsReportRecordsResponseBody) SetRequestId(v string) *LeadsReportRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *LeadsReportRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LeadsReportRecordsResponseBodyData struct {
	// The details about the access denial when the RAM user does not have the required permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the returned result. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// []
	Data []*LeadsReportRecordsResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The prompt message.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	Msg     *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The next token for cursor-based pagination. An empty value indicates that all data has been read.
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The pagination information compatible with the legacy fenxiao-service API.
	PageInfo *LeadsReportRecordsResponseBodyDataPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9C14ADFE-DF0A-54D4-8BD5-45D0839246B4
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 28
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s LeadsReportRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s LeadsReportRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *LeadsReportRecordsResponseBodyData) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsReportRecordsResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *LeadsReportRecordsResponseBodyData) GetData() []*LeadsReportRecordsResponseBodyDataData {
	return s.Data
}

func (s *LeadsReportRecordsResponseBodyData) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsReportRecordsResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *LeadsReportRecordsResponseBodyData) GetMsg() *string {
	return s.Msg
}

func (s *LeadsReportRecordsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *LeadsReportRecordsResponseBodyData) GetPageInfo() *LeadsReportRecordsResponseBodyDataPageInfo {
	return s.PageInfo
}

func (s *LeadsReportRecordsResponseBodyData) GetPageNo() *int32 {
	return s.PageNo
}

func (s *LeadsReportRecordsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *LeadsReportRecordsResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsReportRecordsResponseBodyData) GetTotal() *int32 {
	return s.Total
}

func (s *LeadsReportRecordsResponseBodyData) SetAccessDeniedDetail(v string) *LeadsReportRecordsResponseBodyData {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetCode(v string) *LeadsReportRecordsResponseBodyData {
	s.Code = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetData(v []*LeadsReportRecordsResponseBodyDataData) *LeadsReportRecordsResponseBodyData {
	s.Data = v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetHttpStatusCode(v int32) *LeadsReportRecordsResponseBodyData {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetMessage(v string) *LeadsReportRecordsResponseBodyData {
	s.Message = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetMsg(v string) *LeadsReportRecordsResponseBodyData {
	s.Msg = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetNextToken(v string) *LeadsReportRecordsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetPageInfo(v *LeadsReportRecordsResponseBodyDataPageInfo) *LeadsReportRecordsResponseBodyData {
	s.PageInfo = v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetPageNo(v int32) *LeadsReportRecordsResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetPageSize(v int32) *LeadsReportRecordsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetRequestId(v string) *LeadsReportRecordsResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) SetTotal(v int32) *LeadsReportRecordsResponseBodyData {
	s.Total = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyData) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LeadsReportRecordsResponseBodyDataData struct {
	// The name of the contact.
	//
	// example:
	//
	// Zhang San
	ContactName *string `json:"ContactName,omitempty" xml:"ContactName,omitempty"`
	// The UID of the customer.
	//
	// example:
	//
	// 123432765843
	EndUserUid *int64 `json:"EndUserUid,omitempty" xml:"EndUserUid,omitempty"`
	// The time when the record was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1655951601000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The ID of the registration record.
	//
	// example:
	//
	// 287434
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The mobile phone number. The number is masked, such as 138****5678.
	//
	// example:
	//
	// 138****5678
	Mobile *string `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// The name of the customer.
	//
	// example:
	//
	// XXX Technology Co., Ltd
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The name of the most recent operator. If the operation is performed by the Alibaba Cloud account, the logon name of the Alibaba Cloud account is returned. If the operation is performed by a RAM user, the logon name of the RAM user is returned.
	//
	// example:
	//
	// finance@cathay-ins.com.cn
	OperatorName *string `json:"OperatorName,omitempty" xml:"OperatorName,omitempty"`
	// The remarks.
	//
	// example:
	//
	// Communicated
	Remarks *string `json:"Remarks,omitempty" xml:"Remarks,omitempty"`
	// The registration status. Valid values:
	//
	// - 1: Registration succeeded.
	//
	// - 2: Registration expired.
	//
	// - 3: Association succeeded.
	//
	// example:
	//
	// 3
	ReportStatus *int32 `json:"ReportStatus,omitempty" xml:"ReportStatus,omitempty"`
}

func (s LeadsReportRecordsResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s LeadsReportRecordsResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *LeadsReportRecordsResponseBodyDataData) GetContactName() *string {
	return s.ContactName
}

func (s *LeadsReportRecordsResponseBodyDataData) GetEndUserUid() *int64 {
	return s.EndUserUid
}

func (s *LeadsReportRecordsResponseBodyDataData) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *LeadsReportRecordsResponseBodyDataData) GetId() *int64 {
	return s.Id
}

func (s *LeadsReportRecordsResponseBodyDataData) GetMobile() *string {
	return s.Mobile
}

func (s *LeadsReportRecordsResponseBodyDataData) GetName() *string {
	return s.Name
}

func (s *LeadsReportRecordsResponseBodyDataData) GetOperatorName() *string {
	return s.OperatorName
}

func (s *LeadsReportRecordsResponseBodyDataData) GetRemarks() *string {
	return s.Remarks
}

func (s *LeadsReportRecordsResponseBodyDataData) GetReportStatus() *int32 {
	return s.ReportStatus
}

func (s *LeadsReportRecordsResponseBodyDataData) SetContactName(v string) *LeadsReportRecordsResponseBodyDataData {
	s.ContactName = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetEndUserUid(v int64) *LeadsReportRecordsResponseBodyDataData {
	s.EndUserUid = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetGmtCreate(v int64) *LeadsReportRecordsResponseBodyDataData {
	s.GmtCreate = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetId(v int64) *LeadsReportRecordsResponseBodyDataData {
	s.Id = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetMobile(v string) *LeadsReportRecordsResponseBodyDataData {
	s.Mobile = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetName(v string) *LeadsReportRecordsResponseBodyDataData {
	s.Name = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetOperatorName(v string) *LeadsReportRecordsResponseBodyDataData {
	s.OperatorName = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetRemarks(v string) *LeadsReportRecordsResponseBodyDataData {
	s.Remarks = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) SetReportStatus(v int32) *LeadsReportRecordsResponseBodyDataData {
	s.ReportStatus = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataData) Validate() error {
	return dara.Validate(s)
}

type LeadsReportRecordsResponseBodyDataPageInfo struct {
	// The current page number.
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of entries per page.
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s LeadsReportRecordsResponseBodyDataPageInfo) String() string {
	return dara.Prettify(s)
}

func (s LeadsReportRecordsResponseBodyDataPageInfo) GoString() string {
	return s.String()
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) GetPage() *int32 {
	return s.Page
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) GetTotal() *int32 {
	return s.Total
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) SetPage(v int32) *LeadsReportRecordsResponseBodyDataPageInfo {
	s.Page = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) SetPageSize(v int32) *LeadsReportRecordsResponseBodyDataPageInfo {
	s.PageSize = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) SetTotal(v int32) *LeadsReportRecordsResponseBodyDataPageInfo {
	s.Total = &v
	return s
}

func (s *LeadsReportRecordsResponseBodyDataPageInfo) Validate() error {
	return dara.Validate(s)
}
