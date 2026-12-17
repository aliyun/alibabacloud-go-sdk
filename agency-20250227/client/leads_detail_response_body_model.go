// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *LeadsDetailResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *LeadsDetailResponseBody
	GetCode() *string
	SetData(v *LeadsDetailResponseBodyData) *LeadsDetailResponseBody
	GetData() *LeadsDetailResponseBodyData
	SetHttpStatusCode(v int32) *LeadsDetailResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *LeadsDetailResponseBody
	GetMessage() *string
	SetMsg(v string) *LeadsDetailResponseBody
	GetMsg() *string
	SetRequestId(v string) *LeadsDetailResponseBody
	GetRequestId() *string
}

type LeadsDetailResponseBody struct {
	// The detailed information about the access denial when RAM permissions are missing.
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
	Data *LeadsDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// The message. This parameter is the same as Message.
	//
	// example:
	//
	// SUCCESS
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A0FA67-A598-54F4-95F5-F57AE19E6D5C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s LeadsDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s LeadsDetailResponseBody) GoString() string {
	return s.String()
}

func (s *LeadsDetailResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *LeadsDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *LeadsDetailResponseBody) GetData() *LeadsDetailResponseBodyData {
	return s.Data
}

func (s *LeadsDetailResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *LeadsDetailResponseBody) GetMessage() *string {
	return s.Message
}

func (s *LeadsDetailResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *LeadsDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *LeadsDetailResponseBody) SetAccessDeniedDetail(v string) *LeadsDetailResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *LeadsDetailResponseBody) SetCode(v string) *LeadsDetailResponseBody {
	s.Code = &v
	return s
}

func (s *LeadsDetailResponseBody) SetData(v *LeadsDetailResponseBodyData) *LeadsDetailResponseBody {
	s.Data = v
	return s
}

func (s *LeadsDetailResponseBody) SetHttpStatusCode(v int32) *LeadsDetailResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *LeadsDetailResponseBody) SetMessage(v string) *LeadsDetailResponseBody {
	s.Message = &v
	return s
}

func (s *LeadsDetailResponseBody) SetMsg(v string) *LeadsDetailResponseBody {
	s.Msg = &v
	return s
}

func (s *LeadsDetailResponseBody) SetRequestId(v string) *LeadsDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *LeadsDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LeadsDetailResponseBodyData struct {
	// The ID of the assigned employee.
	//
	// example:
	//
	// 12231
	AssignedEmpId *string `json:"AssignedEmpId,omitempty" xml:"AssignedEmpId,omitempty"`
	// The name of the assigned employee.
	//
	// example:
	//
	// Zhang San
	AssignedEmpName *string `json:"AssignedEmpName,omitempty" xml:"AssignedEmpName,omitempty"`
	// The customer CID.
	Cid *int64 `json:"Cid,omitempty" xml:"Cid,omitempty"`
	// The customer name.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The creation time. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1556529050000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time of the last operation. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1556529050000
	GmtLastOperate *int64 `json:"GmtLastOperate,omitempty" xml:"GmtLastOperate,omitempty"`
	// The end time of the protection period. The value is a millisecond timestamp.
	//
	// example:
	//
	// 1556529050000
	GmtProtectionEnd *int64 `json:"GmtProtectionEnd,omitempty" xml:"GmtProtectionEnd,omitempty"`
	// The lead ID.
	//
	// example:
	//
	// 1231
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The lead name.
	//
	// example:
	//
	// MaaS-Customers who called Qwen series models on Model Studio in the last 30 days-Enterprise
	LeadsName *string `json:"LeadsName,omitempty" xml:"LeadsName,omitempty"`
	// The lead status. Valid values: 1: Pending. 2: Following up. 3: No interest. 4: Interested. 5: Expired.
	//
	// example:
	//
	// 1
	LeadsStatus *int32 `json:"LeadsStatus,omitempty" xml:"LeadsStatus,omitempty"`
	// The lead tag.
	//
	// example:
	//
	// maas
	LeadsTag *string `json:"LeadsTag,omitempty" xml:"LeadsTag,omitempty"`
	// The lead type.
	//
	// example:
	//
	// 1
	LeadsType *int32 `json:"LeadsType,omitempty" xml:"LeadsType,omitempty"`
	// The name of the last operator.
	//
	// example:
	//
	// Zhang San
	OperatorName *string `json:"OperatorName,omitempty" xml:"OperatorName,omitempty"`
	// The recommendation reason.
	//
	// example:
	//
	// The customer is an unassociated enterprise in the public pool and has called Qwen series models on the Model Studio platform in the last 30 days. Follow up on the customer\"s MaaS-related requirements
	RecommendReason *string `json:"RecommendReason,omitempty" xml:"RecommendReason,omitempty"`
}

func (s LeadsDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s LeadsDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *LeadsDetailResponseBodyData) GetAssignedEmpId() *string {
	return s.AssignedEmpId
}

func (s *LeadsDetailResponseBodyData) GetAssignedEmpName() *string {
	return s.AssignedEmpName
}

func (s *LeadsDetailResponseBodyData) GetCid() *int64 {
	return s.Cid
}

func (s *LeadsDetailResponseBodyData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *LeadsDetailResponseBodyData) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *LeadsDetailResponseBodyData) GetGmtLastOperate() *int64 {
	return s.GmtLastOperate
}

func (s *LeadsDetailResponseBodyData) GetGmtProtectionEnd() *int64 {
	return s.GmtProtectionEnd
}

func (s *LeadsDetailResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *LeadsDetailResponseBodyData) GetLeadsName() *string {
	return s.LeadsName
}

func (s *LeadsDetailResponseBodyData) GetLeadsStatus() *int32 {
	return s.LeadsStatus
}

func (s *LeadsDetailResponseBodyData) GetLeadsTag() *string {
	return s.LeadsTag
}

func (s *LeadsDetailResponseBodyData) GetLeadsType() *int32 {
	return s.LeadsType
}

func (s *LeadsDetailResponseBodyData) GetOperatorName() *string {
	return s.OperatorName
}

func (s *LeadsDetailResponseBodyData) GetRecommendReason() *string {
	return s.RecommendReason
}

func (s *LeadsDetailResponseBodyData) SetAssignedEmpId(v string) *LeadsDetailResponseBodyData {
	s.AssignedEmpId = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetAssignedEmpName(v string) *LeadsDetailResponseBodyData {
	s.AssignedEmpName = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetCid(v int64) *LeadsDetailResponseBodyData {
	s.Cid = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetCustomerName(v string) *LeadsDetailResponseBodyData {
	s.CustomerName = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetGmtCreate(v int64) *LeadsDetailResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetGmtLastOperate(v int64) *LeadsDetailResponseBodyData {
	s.GmtLastOperate = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetGmtProtectionEnd(v int64) *LeadsDetailResponseBodyData {
	s.GmtProtectionEnd = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetId(v int64) *LeadsDetailResponseBodyData {
	s.Id = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetLeadsName(v string) *LeadsDetailResponseBodyData {
	s.LeadsName = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetLeadsStatus(v int32) *LeadsDetailResponseBodyData {
	s.LeadsStatus = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetLeadsTag(v string) *LeadsDetailResponseBodyData {
	s.LeadsTag = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetLeadsType(v int32) *LeadsDetailResponseBodyData {
	s.LeadsType = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetOperatorName(v string) *LeadsDetailResponseBodyData {
	s.OperatorName = &v
	return s
}

func (s *LeadsDetailResponseBodyData) SetRecommendReason(v string) *LeadsDetailResponseBodyData {
	s.RecommendReason = &v
	return s
}

func (s *LeadsDetailResponseBodyData) Validate() error {
	return dara.Validate(s)
}
