// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *LeadsListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *LeadsListResponseBody
	GetCode() *string
	SetData(v *LeadsListResponseBodyData) *LeadsListResponseBody
	GetData() *LeadsListResponseBodyData
	SetHttpStatusCode(v int32) *LeadsListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *LeadsListResponseBody
	GetMessage() *string
	SetMsg(v string) *LeadsListResponseBody
	GetMsg() *string
	SetRequestId(v string) *LeadsListResponseBody
	GetRequestId() *string
}

type LeadsListResponseBody struct {
	// The detailed information about access denial returned by the POP API when RAM permissions are insufficient.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code.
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
	Data *LeadsListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The message, same as Message.
	//
	// example:
	//
	// SUCCESS
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A1239A-7A52-5746-B35C-5A1AD304F2D7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s LeadsListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LeadsListResponseBody) GoString() string {
	return s.String()
}

func (s *LeadsListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsListResponseBody) GetCode() *string {
	return s.Code
}

func (s *LeadsListResponseBody) GetData() *LeadsListResponseBodyData {
	return s.Data
}

func (s *LeadsListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *LeadsListResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *LeadsListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsListResponseBody) SetAccessDeniedDetail(v string) *LeadsListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsListResponseBody) SetCode(v string) *LeadsListResponseBody {
	s.Code = &v
	return s
}

func (s *LeadsListResponseBody) SetData(v *LeadsListResponseBodyData) *LeadsListResponseBody {
	s.Data = v
	return s
}

func (s *LeadsListResponseBody) SetHttpStatusCode(v int32) *LeadsListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsListResponseBody) SetMessage(v string) *LeadsListResponseBody {
	s.Message = &v
	return s
}

func (s *LeadsListResponseBody) SetMsg(v string) *LeadsListResponseBody {
	s.Msg = &v
	return s
}

func (s *LeadsListResponseBody) SetRequestId(v string) *LeadsListResponseBody {
	s.RequestId = &v
	return s
}

func (s *LeadsListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LeadsListResponseBodyData struct {
	// The detailed information about access denial returned by the POP API when RAM permissions are insufficient.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code.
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
	Data []*LeadsListResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// SUCCESS
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The message, same as Message.
	//
	// example:
	//
	// SUCCESS
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The next page cursor for cursor-based pagination. An empty value indicates that all data has been retrieved.
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The pagination information.
	//
	// example:
	//
	// {}
	PageInfo *LeadsListResponseBodyDataPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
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
	// 16
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s LeadsListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s LeadsListResponseBodyData) GoString() string {
	return s.String()
}

func (s *LeadsListResponseBodyData) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsListResponseBodyData) GetCode() *string {
	return s.Code
}

func (s *LeadsListResponseBodyData) GetData() []*LeadsListResponseBodyDataData {
	return s.Data
}

func (s *LeadsListResponseBodyData) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsListResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *LeadsListResponseBodyData) GetMsg() *string {
	return s.Msg
}

func (s *LeadsListResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *LeadsListResponseBodyData) GetPageInfo() *LeadsListResponseBodyDataPageInfo {
	return s.PageInfo
}

func (s *LeadsListResponseBodyData) GetPageNo() *int32 {
	return s.PageNo
}

func (s *LeadsListResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *LeadsListResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsListResponseBodyData) GetTotal() *int32 {
	return s.Total
}

func (s *LeadsListResponseBodyData) SetAccessDeniedDetail(v string) *LeadsListResponseBodyData {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsListResponseBodyData) SetCode(v string) *LeadsListResponseBodyData {
	s.Code = &v
	return s
}

func (s *LeadsListResponseBodyData) SetData(v []*LeadsListResponseBodyDataData) *LeadsListResponseBodyData {
	s.Data = v
	return s
}

func (s *LeadsListResponseBodyData) SetHttpStatusCode(v int32) *LeadsListResponseBodyData {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsListResponseBodyData) SetMessage(v string) *LeadsListResponseBodyData {
	s.Message = &v
	return s
}

func (s *LeadsListResponseBodyData) SetMsg(v string) *LeadsListResponseBodyData {
	s.Msg = &v
	return s
}

func (s *LeadsListResponseBodyData) SetNextToken(v string) *LeadsListResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *LeadsListResponseBodyData) SetPageInfo(v *LeadsListResponseBodyDataPageInfo) *LeadsListResponseBodyData {
	s.PageInfo = v
	return s
}

func (s *LeadsListResponseBodyData) SetPageNo(v int32) *LeadsListResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *LeadsListResponseBodyData) SetPageSize(v int32) *LeadsListResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *LeadsListResponseBodyData) SetRequestId(v string) *LeadsListResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *LeadsListResponseBodyData) SetTotal(v int32) *LeadsListResponseBodyData {
	s.Total = &v
	return s
}

func (s *LeadsListResponseBodyData) Validate() error {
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

type LeadsListResponseBodyDataData struct {
	// The ID of the assigned employee.
	//
	// example:
	//
	// 123231
	AssignedEmpId *string `json:"AssignedEmpId,omitempty" xml:"AssignedEmpId,omitempty"`
	// The name of the assigned employee.
	//
	// example:
	//
	// 张三
	AssignedEmpName *string `json:"AssignedEmpName,omitempty" xml:"AssignedEmpName,omitempty"`
	// The account association type.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The name of the customer.
	//
	// example:
	//
	// XXX科技有限公司
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The creation time. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1556529050000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last operation time. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1556529050000
	GmtLastOperate *int64 `json:"GmtLastOperate,omitempty" xml:"GmtLastOperate,omitempty"`
	// The protection period expiration time. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1556529050000
	GmtProtectionEnd *int64 `json:"GmtProtectionEnd,omitempty" xml:"GmtProtectionEnd,omitempty"`
	// The primary key ID of the lead.
	//
	// example:
	//
	// 45
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the lead.
	//
	// example:
	//
	// MaaS-近30天在百炼有较多调用次数-企业
	LeadsName *string `json:"LeadsName,omitempty" xml:"LeadsName,omitempty"`
	// The lead status. Valid values: 1 = Pending, 2 = Following up, 3 = Not interested, 4 = Interested, 5 = Expired.
	//
	// example:
	//
	// 1
	LeadsStatus *int32 `json:"LeadsStatus,omitempty" xml:"LeadsStatus,omitempty"`
	// The tag of the lead.
	//
	// example:
	//
	// maas
	LeadsTag *string `json:"LeadsTag,omitempty" xml:"LeadsTag,omitempty"`
	// The type of the lead.
	//
	// example:
	//
	// 1
	LeadsType *int32 `json:"LeadsType,omitempty" xml:"LeadsType,omitempty"`
	// The name of the last operator.
	//
	// example:
	//
	// 张三
	OperatorName *string `json:"OperatorName,omitempty" xml:"OperatorName,omitempty"`
	// The reason for recommendation.
	//
	// example:
	//
	// 客户为公海未关联企业，近30天有百炼平Qwen系列模型调用，请跟进客户MaaS相关需求
	RecommendReason *string `json:"RecommendReason,omitempty" xml:"RecommendReason,omitempty"`
	// The number of reports.
	//
	// example:
	//
	// 1
	ReportCount *int32 `json:"ReportCount,omitempty" xml:"ReportCount,omitempty"`
	// The number of successful reports.
	//
	// example:
	//
	// 1
	ReportSuccessCount *int32 `json:"ReportSuccessCount,omitempty" xml:"ReportSuccessCount,omitempty"`
}

func (s LeadsListResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s LeadsListResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *LeadsListResponseBodyDataData) GetAssignedEmpId() *string {
	return s.AssignedEmpId
}

func (s *LeadsListResponseBodyDataData) GetAssignedEmpName() *string {
	return s.AssignedEmpName
}

func (s *LeadsListResponseBodyDataData) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *LeadsListResponseBodyDataData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *LeadsListResponseBodyDataData) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *LeadsListResponseBodyDataData) GetGmtLastOperate() *int64 {
	return s.GmtLastOperate
}

func (s *LeadsListResponseBodyDataData) GetGmtProtectionEnd() *int64 {
	return s.GmtProtectionEnd
}

func (s *LeadsListResponseBodyDataData) GetId() *int64 {
	return s.Id
}

func (s *LeadsListResponseBodyDataData) GetLeadsName() *string {
	return s.LeadsName
}

func (s *LeadsListResponseBodyDataData) GetLeadsStatus() *int32 {
	return s.LeadsStatus
}

func (s *LeadsListResponseBodyDataData) GetLeadsTag() *string {
	return s.LeadsTag
}

func (s *LeadsListResponseBodyDataData) GetLeadsType() *int32 {
	return s.LeadsType
}

func (s *LeadsListResponseBodyDataData) GetOperatorName() *string {
	return s.OperatorName
}

func (s *LeadsListResponseBodyDataData) GetRecommendReason() *string {
	return s.RecommendReason
}

func (s *LeadsListResponseBodyDataData) GetReportCount() *int32 {
	return s.ReportCount
}

func (s *LeadsListResponseBodyDataData) GetReportSuccessCount() *int32 {
	return s.ReportSuccessCount
}

func (s *LeadsListResponseBodyDataData) SetAssignedEmpId(v string) *LeadsListResponseBodyDataData {
	s.AssignedEmpId = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetAssignedEmpName(v string) *LeadsListResponseBodyDataData {
	s.AssignedEmpName = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetBusinessRelationType(v int32) *LeadsListResponseBodyDataData {
	s.BusinessRelationType = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetCustomerName(v string) *LeadsListResponseBodyDataData {
	s.CustomerName = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetGmtCreate(v int64) *LeadsListResponseBodyDataData {
	s.GmtCreate = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetGmtLastOperate(v int64) *LeadsListResponseBodyDataData {
	s.GmtLastOperate = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetGmtProtectionEnd(v int64) *LeadsListResponseBodyDataData {
	s.GmtProtectionEnd = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetId(v int64) *LeadsListResponseBodyDataData {
	s.Id = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetLeadsName(v string) *LeadsListResponseBodyDataData {
	s.LeadsName = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetLeadsStatus(v int32) *LeadsListResponseBodyDataData {
	s.LeadsStatus = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetLeadsTag(v string) *LeadsListResponseBodyDataData {
	s.LeadsTag = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetLeadsType(v int32) *LeadsListResponseBodyDataData {
	s.LeadsType = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetOperatorName(v string) *LeadsListResponseBodyDataData {
	s.OperatorName = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetRecommendReason(v string) *LeadsListResponseBodyDataData {
	s.RecommendReason = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetReportCount(v int32) *LeadsListResponseBodyDataData {
	s.ReportCount = &v
	return s
}

func (s *LeadsListResponseBodyDataData) SetReportSuccessCount(v int32) *LeadsListResponseBodyDataData {
	s.ReportSuccessCount = &v
	return s
}

func (s *LeadsListResponseBodyDataData) Validate() error {
	return dara.Validate(s)
}

type LeadsListResponseBodyDataPageInfo struct {
	// The current page number.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 20
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s LeadsListResponseBodyDataPageInfo) String() string {
	return dara.Prettify(s)
}

func (s LeadsListResponseBodyDataPageInfo) GoString() string {
	return s.String()
}

func (s *LeadsListResponseBodyDataPageInfo) GetPage() *int32 {
	return s.Page
}

func (s *LeadsListResponseBodyDataPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *LeadsListResponseBodyDataPageInfo) GetTotal() *int32 {
	return s.Total
}

func (s *LeadsListResponseBodyDataPageInfo) SetPage(v int32) *LeadsListResponseBodyDataPageInfo {
	s.Page = &v
	return s
}

func (s *LeadsListResponseBodyDataPageInfo) SetPageSize(v int32) *LeadsListResponseBodyDataPageInfo {
	s.PageSize = &v
	return s
}

func (s *LeadsListResponseBodyDataPageInfo) SetTotal(v int32) *LeadsListResponseBodyDataPageInfo {
	s.Total = &v
	return s
}

func (s *LeadsListResponseBodyDataPageInfo) Validate() error {
	return dara.Validate(s)
}
