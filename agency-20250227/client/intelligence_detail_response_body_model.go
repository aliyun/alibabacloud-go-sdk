// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *IntelligenceDetailResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *IntelligenceDetailResponseBody
	GetCode() *string
	SetData(v *IntelligenceDetailResponseBodyData) *IntelligenceDetailResponseBody
	GetData() *IntelligenceDetailResponseBodyData
	SetHttpStatusCode(v int32) *IntelligenceDetailResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *IntelligenceDetailResponseBody
	GetMessage() *string
	SetMsg(v string) *IntelligenceDetailResponseBody
	GetMsg() *string
	SetRequestId(v string) *IntelligenceDetailResponseBody
	GetRequestId() *string
}

type IntelligenceDetailResponseBody struct {
	// The details of the access denial when the RAM user lacks the required permissions.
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
	Data *IntelligenceDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The message.
	//
	// example:
	//
	// success
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9C14ADFE-DF0A-54D4-8BD5-45D0839246B4
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s IntelligenceDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceDetailResponseBody) GoString() string {
	return s.String()
}

func (s *IntelligenceDetailResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *IntelligenceDetailResponseBody) GetCode() *string {
	return s.Code
}

func (s *IntelligenceDetailResponseBody) GetData() *IntelligenceDetailResponseBodyData {
	return s.Data
}

func (s *IntelligenceDetailResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *IntelligenceDetailResponseBody) GetMessage() *string {
	return s.Message
}

func (s *IntelligenceDetailResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *IntelligenceDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *IntelligenceDetailResponseBody) SetAccessDeniedDetail(v string) *IntelligenceDetailResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *IntelligenceDetailResponseBody) SetCode(v string) *IntelligenceDetailResponseBody {
	s.Code = &v
	return s
}

func (s *IntelligenceDetailResponseBody) SetData(v *IntelligenceDetailResponseBodyData) *IntelligenceDetailResponseBody {
	s.Data = v
	return s
}

func (s *IntelligenceDetailResponseBody) SetHttpStatusCode(v int32) *IntelligenceDetailResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *IntelligenceDetailResponseBody) SetMessage(v string) *IntelligenceDetailResponseBody {
	s.Message = &v
	return s
}

func (s *IntelligenceDetailResponseBody) SetMsg(v string) *IntelligenceDetailResponseBody {
	s.Msg = &v
	return s
}

func (s *IntelligenceDetailResponseBody) SetRequestId(v string) *IntelligenceDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *IntelligenceDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type IntelligenceDetailResponseBodyData struct {
	// The Alibaba Cloud logon name of the customer that corresponds to the UID.
	//
	// example:
	//
	// admin
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The account association type. Valid values: 1: Cloud association. 2: MaaS association.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The name of the customer.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The names of the employees following up. Multiple names are separated by commas.
	//
	// example:
	//
	// Zhang San
	EmployeeAccountName *string `json:"EmployeeAccountName,omitempty" xml:"EmployeeAccountName,omitempty"`
	// The latest feedback information.
	//
	// example:
	//
	// Contacted the customer. The customer is interested. An order has been placed
	FeedbackInfo *string `json:"FeedbackInfo,omitempty" xml:"FeedbackInfo,omitempty"`
	// The operator who provided the most recent feedback.
	//
	// example:
	//
	// abc
	FeedbackOperator *string `json:"FeedbackOperator,omitempty" xml:"FeedbackOperator,omitempty"`
	// The feedback status.
	FeedbackStatus *string `json:"FeedbackStatus,omitempty" xml:"FeedbackStatus,omitempty"`
	// The time of the first feedback.
	//
	// example:
	//
	// 2026-05-07 10:27:46
	FeedbackTime *string `json:"FeedbackTime,omitempty" xml:"FeedbackTime,omitempty"`
	// The follow-up duration in working days. This value is calculated only when GroupStatus is 2. Otherwise, the value is null.
	//
	// example:
	//
	// 2
	FollowDays *int32 `json:"FollowDays,omitempty" xml:"FollowDays,omitempty"`
	// The creation time of the group.
	//
	// example:
	//
	// 2026-05-07 10:27:46
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The ID of the group.
	//
	// example:
	//
	// 12331
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The group status. Valid values: 1: Unprocessed. 2: Following up. 3: Not interested. 4: Interested. 5: Invalidated.
	//
	// example:
	//
	// 1
	GroupStatus *int32 `json:"GroupStatus,omitempty" xml:"GroupStatus,omitempty"`
	// The number of intelligence items in the group.
	//
	// example:
	//
	// 2
	IntelligenceCount *int32 `json:"IntelligenceCount,omitempty" xml:"IntelligenceCount,omitempty"`
	// The time of the latest intelligence. This field is used for sorting the list.
	LatestIntelligenceTime *string `json:"LatestIntelligenceTime,omitempty" xml:"LatestIntelligenceTime,omitempty"`
	// The ID of the opportunity associated with the feedback.
	//
	// example:
	//
	// 202610121123
	OpportunityId *string `json:"OpportunityId,omitempty" xml:"OpportunityId,omitempty"`
	// The name of the opportunity associated with the feedback.
	//
	// example:
	//
	// Cloud migration opportunity
	OpportunityName *string `json:"OpportunityName,omitempty" xml:"OpportunityName,omitempty"`
	// The partner PK.
	//
	// example:
	//
	// 123453267812
	PartnerPk *int64 `json:"PartnerPk,omitempty" xml:"PartnerPk,omitempty"`
	// The customer UID.
	//
	// example:
	//
	// 1647668856741998
	Uid *int64 `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s IntelligenceDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *IntelligenceDetailResponseBodyData) GetAccountName() *string {
	return s.AccountName
}

func (s *IntelligenceDetailResponseBodyData) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *IntelligenceDetailResponseBodyData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *IntelligenceDetailResponseBodyData) GetEmployeeAccountName() *string {
	return s.EmployeeAccountName
}

func (s *IntelligenceDetailResponseBodyData) GetFeedbackInfo() *string {
	return s.FeedbackInfo
}

func (s *IntelligenceDetailResponseBodyData) GetFeedbackOperator() *string {
	return s.FeedbackOperator
}

func (s *IntelligenceDetailResponseBodyData) GetFeedbackStatus() *string {
	return s.FeedbackStatus
}

func (s *IntelligenceDetailResponseBodyData) GetFeedbackTime() *string {
	return s.FeedbackTime
}

func (s *IntelligenceDetailResponseBodyData) GetFollowDays() *int32 {
	return s.FollowDays
}

func (s *IntelligenceDetailResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *IntelligenceDetailResponseBodyData) GetGroupId() *int64 {
	return s.GroupId
}

func (s *IntelligenceDetailResponseBodyData) GetGroupStatus() *int32 {
	return s.GroupStatus
}

func (s *IntelligenceDetailResponseBodyData) GetIntelligenceCount() *int32 {
	return s.IntelligenceCount
}

func (s *IntelligenceDetailResponseBodyData) GetLatestIntelligenceTime() *string {
	return s.LatestIntelligenceTime
}

func (s *IntelligenceDetailResponseBodyData) GetOpportunityId() *string {
	return s.OpportunityId
}

func (s *IntelligenceDetailResponseBodyData) GetOpportunityName() *string {
	return s.OpportunityName
}

func (s *IntelligenceDetailResponseBodyData) GetPartnerPk() *int64 {
	return s.PartnerPk
}

func (s *IntelligenceDetailResponseBodyData) GetUid() *int64 {
	return s.Uid
}

func (s *IntelligenceDetailResponseBodyData) SetAccountName(v string) *IntelligenceDetailResponseBodyData {
	s.AccountName = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetBusinessRelationType(v int32) *IntelligenceDetailResponseBodyData {
	s.BusinessRelationType = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetCustomerName(v string) *IntelligenceDetailResponseBodyData {
	s.CustomerName = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetEmployeeAccountName(v string) *IntelligenceDetailResponseBodyData {
	s.EmployeeAccountName = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetFeedbackInfo(v string) *IntelligenceDetailResponseBodyData {
	s.FeedbackInfo = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetFeedbackOperator(v string) *IntelligenceDetailResponseBodyData {
	s.FeedbackOperator = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetFeedbackStatus(v string) *IntelligenceDetailResponseBodyData {
	s.FeedbackStatus = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetFeedbackTime(v string) *IntelligenceDetailResponseBodyData {
	s.FeedbackTime = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetFollowDays(v int32) *IntelligenceDetailResponseBodyData {
	s.FollowDays = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetGmtCreate(v string) *IntelligenceDetailResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetGroupId(v int64) *IntelligenceDetailResponseBodyData {
	s.GroupId = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetGroupStatus(v int32) *IntelligenceDetailResponseBodyData {
	s.GroupStatus = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetIntelligenceCount(v int32) *IntelligenceDetailResponseBodyData {
	s.IntelligenceCount = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetLatestIntelligenceTime(v string) *IntelligenceDetailResponseBodyData {
	s.LatestIntelligenceTime = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetOpportunityId(v string) *IntelligenceDetailResponseBodyData {
	s.OpportunityId = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetOpportunityName(v string) *IntelligenceDetailResponseBodyData {
	s.OpportunityName = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetPartnerPk(v int64) *IntelligenceDetailResponseBodyData {
	s.PartnerPk = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) SetUid(v int64) *IntelligenceDetailResponseBodyData {
	s.Uid = &v
	return s
}

func (s *IntelligenceDetailResponseBodyData) Validate() error {
	return dara.Validate(s)
}
