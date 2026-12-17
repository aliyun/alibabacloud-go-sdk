// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *IntelligenceListResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *IntelligenceListResponseBody
	GetCode() *string
	SetData(v []*IntelligenceListResponseBodyData) *IntelligenceListResponseBody
	GetData() []*IntelligenceListResponseBodyData
	SetHttpStatusCode(v int32) *IntelligenceListResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *IntelligenceListResponseBody
	GetMessage() *string
	SetMsg(v string) *IntelligenceListResponseBody
	GetMsg() *string
	SetNextToken(v string) *IntelligenceListResponseBody
	GetNextToken() *string
	SetPageInfo(v *IntelligenceListResponseBodyPageInfo) *IntelligenceListResponseBody
	GetPageInfo() *IntelligenceListResponseBodyPageInfo
	SetPageNo(v int32) *IntelligenceListResponseBody
	GetPageNo() *int32
	SetPageSize(v int32) *IntelligenceListResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *IntelligenceListResponseBody
	GetRequestId() *string
	SetTotal(v int32) *IntelligenceListResponseBody
	GetTotal() *int32
}

type IntelligenceListResponseBody struct {
	// The details of the access denial when the RAM user does not have the required permissions.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The error code. Valid values:
	//
	// - 200: OK.
	//
	// - 1109: System error.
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
	Data []*IntelligenceListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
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
	Msg     *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The cursor for the next page. An empty value indicates that all data has been read.
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The pagination information of the legacy API.
	PageInfo *IntelligenceListResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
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
	// 01A1570A-43FA-5120-844F-C1327E1392D8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 10
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s IntelligenceListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListResponseBody) GoString() string {
	return s.String()
}

func (s *IntelligenceListResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *IntelligenceListResponseBody) GetCode() *string {
	return s.Code
}

func (s *IntelligenceListResponseBody) GetData() []*IntelligenceListResponseBodyData {
	return s.Data
}

func (s *IntelligenceListResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *IntelligenceListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *IntelligenceListResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *IntelligenceListResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *IntelligenceListResponseBody) GetPageInfo() *IntelligenceListResponseBodyPageInfo {
	return s.PageInfo
}

func (s *IntelligenceListResponseBody) GetPageNo() *int32 {
	return s.PageNo
}

func (s *IntelligenceListResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *IntelligenceListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *IntelligenceListResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *IntelligenceListResponseBody) SetAccessDeniedDetail(v string) *IntelligenceListResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *IntelligenceListResponseBody) SetCode(v string) *IntelligenceListResponseBody {
	s.Code = &v
	return s
}

func (s *IntelligenceListResponseBody) SetData(v []*IntelligenceListResponseBodyData) *IntelligenceListResponseBody {
	s.Data = v
	return s
}

func (s *IntelligenceListResponseBody) SetHttpStatusCode(v int32) *IntelligenceListResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *IntelligenceListResponseBody) SetMessage(v string) *IntelligenceListResponseBody {
	s.Message = &v
	return s
}

func (s *IntelligenceListResponseBody) SetMsg(v string) *IntelligenceListResponseBody {
	s.Msg = &v
	return s
}

func (s *IntelligenceListResponseBody) SetNextToken(v string) *IntelligenceListResponseBody {
	s.NextToken = &v
	return s
}

func (s *IntelligenceListResponseBody) SetPageInfo(v *IntelligenceListResponseBodyPageInfo) *IntelligenceListResponseBody {
	s.PageInfo = v
	return s
}

func (s *IntelligenceListResponseBody) SetPageNo(v int32) *IntelligenceListResponseBody {
	s.PageNo = &v
	return s
}

func (s *IntelligenceListResponseBody) SetPageSize(v int32) *IntelligenceListResponseBody {
	s.PageSize = &v
	return s
}

func (s *IntelligenceListResponseBody) SetRequestId(v string) *IntelligenceListResponseBody {
	s.RequestId = &v
	return s
}

func (s *IntelligenceListResponseBody) SetTotal(v int32) *IntelligenceListResponseBody {
	s.Total = &v
	return s
}

func (s *IntelligenceListResponseBody) Validate() error {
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

type IntelligenceListResponseBodyData struct {
	// The Alibaba Cloud logon name of the customer that corresponds to the UID.
	//
	// example:
	//
	// testdb_user
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The account relation type. Valid values:
	//
	// - 1: Cloud relation.
	//
	// - 2: MaaS relation.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The customer name.
	//
	// example:
	//
	// XXXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The names of the employees following up. Multiple names are separated by commas.
	//
	// example:
	//
	// abc
	EmployeeAccountName *string `json:"EmployeeAccountName,omitempty" xml:"EmployeeAccountName,omitempty"`
	// The follow-up duration in business days. This value is calculated only when GroupStatus is 2. Otherwise, the value is null.
	//
	// example:
	//
	// 2
	FollowDays *int32 `json:"FollowDays,omitempty" xml:"FollowDays,omitempty"`
	// The time when the group was created.
	//
	// example:
	//
	// 2026-05-07 10:27:46
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The group ID.
	//
	// example:
	//
	// 102927
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The group status. Valid values:
	//
	// - 1: Unprocessed.
	//
	// - 2: Following up.
	//
	// - 3: Not interested.
	//
	// - 4: Interested.
	//
	// - 5: Invalid.
	//
	// example:
	//
	// 2
	GroupStatus *int32 `json:"GroupStatus,omitempty" xml:"GroupStatus,omitempty"`
	// The number of intelligence items in the group.
	//
	// example:
	//
	// 2
	IntelligenceCount *int32 `json:"IntelligenceCount,omitempty" xml:"IntelligenceCount,omitempty"`
	// The intelligence details in the group.
	//
	// example:
	//
	// []
	IntelligenceList []*IntelligenceListResponseBodyDataIntelligenceList `json:"IntelligenceList,omitempty" xml:"IntelligenceList,omitempty" type:"Repeated"`
	// The time of the latest intelligence item. This field is used for sorting the list.
	LatestIntelligenceTime *string `json:"LatestIntelligenceTime,omitempty" xml:"LatestIntelligenceTime,omitempty"`
	// The partner PK.
	//
	// example:
	//
	// 1235461276521
	PartnerPk *int64 `json:"PartnerPk,omitempty" xml:"PartnerPk,omitempty"`
	// The customer UID.
	//
	// example:
	//
	// 1647668856741998
	Uid *int64 `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s IntelligenceListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListResponseBodyData) GoString() string {
	return s.String()
}

func (s *IntelligenceListResponseBodyData) GetAccountName() *string {
	return s.AccountName
}

func (s *IntelligenceListResponseBodyData) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *IntelligenceListResponseBodyData) GetCustomerName() *string {
	return s.CustomerName
}

func (s *IntelligenceListResponseBodyData) GetEmployeeAccountName() *string {
	return s.EmployeeAccountName
}

func (s *IntelligenceListResponseBodyData) GetFollowDays() *int32 {
	return s.FollowDays
}

func (s *IntelligenceListResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *IntelligenceListResponseBodyData) GetGroupId() *int64 {
	return s.GroupId
}

func (s *IntelligenceListResponseBodyData) GetGroupStatus() *int32 {
	return s.GroupStatus
}

func (s *IntelligenceListResponseBodyData) GetIntelligenceCount() *int32 {
	return s.IntelligenceCount
}

func (s *IntelligenceListResponseBodyData) GetIntelligenceList() []*IntelligenceListResponseBodyDataIntelligenceList {
	return s.IntelligenceList
}

func (s *IntelligenceListResponseBodyData) GetLatestIntelligenceTime() *string {
	return s.LatestIntelligenceTime
}

func (s *IntelligenceListResponseBodyData) GetPartnerPk() *int64 {
	return s.PartnerPk
}

func (s *IntelligenceListResponseBodyData) GetUid() *int64 {
	return s.Uid
}

func (s *IntelligenceListResponseBodyData) SetAccountName(v string) *IntelligenceListResponseBodyData {
	s.AccountName = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetBusinessRelationType(v int32) *IntelligenceListResponseBodyData {
	s.BusinessRelationType = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetCustomerName(v string) *IntelligenceListResponseBodyData {
	s.CustomerName = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetEmployeeAccountName(v string) *IntelligenceListResponseBodyData {
	s.EmployeeAccountName = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetFollowDays(v int32) *IntelligenceListResponseBodyData {
	s.FollowDays = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetGmtCreate(v string) *IntelligenceListResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetGroupId(v int64) *IntelligenceListResponseBodyData {
	s.GroupId = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetGroupStatus(v int32) *IntelligenceListResponseBodyData {
	s.GroupStatus = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetIntelligenceCount(v int32) *IntelligenceListResponseBodyData {
	s.IntelligenceCount = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetIntelligenceList(v []*IntelligenceListResponseBodyDataIntelligenceList) *IntelligenceListResponseBodyData {
	s.IntelligenceList = v
	return s
}

func (s *IntelligenceListResponseBodyData) SetLatestIntelligenceTime(v string) *IntelligenceListResponseBodyData {
	s.LatestIntelligenceTime = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetPartnerPk(v int64) *IntelligenceListResponseBodyData {
	s.PartnerPk = &v
	return s
}

func (s *IntelligenceListResponseBodyData) SetUid(v int64) *IntelligenceListResponseBodyData {
	s.Uid = &v
	return s
}

func (s *IntelligenceListResponseBodyData) Validate() error {
	if s.IntelligenceList != nil {
		for _, item := range s.IntelligenceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type IntelligenceListResponseBodyDataIntelligenceList struct {
	// The account relation type. Valid values:
	//
	// - 1: Cloud relation.
	//
	// - 2: MaaS relation.
	//
	// example:
	//
	// 1
	BusinessRelationType *int32 `json:"BusinessRelationType,omitempty" xml:"BusinessRelationType,omitempty"`
	// The customer name.
	//
	// example:
	//
	// XXX Co., Ltd
	CustomerName *string `json:"CustomerName,omitempty" xml:"CustomerName,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-06-09 10:12:53
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The intelligence ID.
	//
	// example:
	//
	// 1819180
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The original intelligence ID in the intelligence system.
	IntelligenceId *string `json:"IntelligenceId,omitempty" xml:"IntelligenceId,omitempty"`
	// The intelligence name.
	//
	// example:
	//
	// Customers with insufficient MaaS-Qoder seats - Enterprise
	IntelligenceName *string `json:"IntelligenceName,omitempty" xml:"IntelligenceName,omitempty"`
	// The intelligence status. Valid values:
	//
	// - 1: Unprocessed.
	//
	// - 2: Following up.
	//
	// - 3: Not interested.
	//
	// - 4: Interested.
	//
	// - 5: Invalid.
	//
	// example:
	//
	// 2
	IntelligenceStatus *int32 `json:"IntelligenceStatus,omitempty" xml:"IntelligenceStatus,omitempty"`
	// The intelligence type. Valid values:
	//
	// - 1: Customer.
	//
	// example:
	//
	// 1
	IntelligenceType *int32 `json:"IntelligenceType,omitempty" xml:"IntelligenceType,omitempty"`
	// The recommendation reason.
	//
	// example:
	//
	// The customer has invoked the qwen3.8-max model in the last 7 days. Follow up on the MaaS opportunity for the customer
	RecommendReason *string `json:"RecommendReason,omitempty" xml:"RecommendReason,omitempty"`
	// The customer UID.
	//
	// example:
	//
	// 1816896780933758
	Uid *int64 `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s IntelligenceListResponseBodyDataIntelligenceList) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListResponseBodyDataIntelligenceList) GoString() string {
	return s.String()
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetBusinessRelationType() *int32 {
	return s.BusinessRelationType
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetCustomerName() *string {
	return s.CustomerName
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetId() *int64 {
	return s.Id
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetIntelligenceId() *string {
	return s.IntelligenceId
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetIntelligenceName() *string {
	return s.IntelligenceName
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetIntelligenceStatus() *int32 {
	return s.IntelligenceStatus
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetIntelligenceType() *int32 {
	return s.IntelligenceType
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetRecommendReason() *string {
	return s.RecommendReason
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) GetUid() *int64 {
	return s.Uid
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetBusinessRelationType(v int32) *IntelligenceListResponseBodyDataIntelligenceList {
	s.BusinessRelationType = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetCustomerName(v string) *IntelligenceListResponseBodyDataIntelligenceList {
	s.CustomerName = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetGmtCreate(v string) *IntelligenceListResponseBodyDataIntelligenceList {
	s.GmtCreate = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetId(v int64) *IntelligenceListResponseBodyDataIntelligenceList {
	s.Id = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetIntelligenceId(v string) *IntelligenceListResponseBodyDataIntelligenceList {
	s.IntelligenceId = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetIntelligenceName(v string) *IntelligenceListResponseBodyDataIntelligenceList {
	s.IntelligenceName = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetIntelligenceStatus(v int32) *IntelligenceListResponseBodyDataIntelligenceList {
	s.IntelligenceStatus = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetIntelligenceType(v int32) *IntelligenceListResponseBodyDataIntelligenceList {
	s.IntelligenceType = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetRecommendReason(v string) *IntelligenceListResponseBodyDataIntelligenceList {
	s.RecommendReason = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) SetUid(v int64) *IntelligenceListResponseBodyDataIntelligenceList {
	s.Uid = &v
	return s
}

func (s *IntelligenceListResponseBodyDataIntelligenceList) Validate() error {
	return dara.Validate(s)
}

type IntelligenceListResponseBodyPageInfo struct {
	// The current page number.
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of entries per page.
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s IntelligenceListResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *IntelligenceListResponseBodyPageInfo) GetPage() *int32 {
	return s.Page
}

func (s *IntelligenceListResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *IntelligenceListResponseBodyPageInfo) GetTotal() *int32 {
	return s.Total
}

func (s *IntelligenceListResponseBodyPageInfo) SetPage(v int32) *IntelligenceListResponseBodyPageInfo {
	s.Page = &v
	return s
}

func (s *IntelligenceListResponseBodyPageInfo) SetPageSize(v int32) *IntelligenceListResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *IntelligenceListResponseBodyPageInfo) SetTotal(v int32) *IntelligenceListResponseBodyPageInfo {
	s.Total = &v
	return s
}

func (s *IntelligenceListResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
