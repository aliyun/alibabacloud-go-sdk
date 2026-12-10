// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQualityResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetChannelTypeName(v string) *GetQualityResultResponseBody
	GetChannelTypeName() *string
	SetCode(v string) *GetQualityResultResponseBody
	GetCode() *string
	SetData(v *GetQualityResultResponseBodyData) *GetQualityResultResponseBody
	GetData() *GetQualityResultResponseBodyData
	SetMessage(v string) *GetQualityResultResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetQualityResultResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetQualityResultResponseBody
	GetSuccess() *bool
}

type GetQualityResultResponseBody struct {
	// The name of the channel type.
	//
	// example:
	//
	// Online
	ChannelTypeName *string `json:"ChannelTypeName,omitempty" xml:"ChannelTypeName,omitempty"`
	// The status code. A value of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The quality inspection task data.
	Data *GetQualityResultResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The description of the status code.
	//
	// example:
	//
	// xxxx
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EE338D98-9BD3-4413-B165
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API call is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetQualityResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetQualityResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetQualityResultResponseBody) GetChannelTypeName() *string {
	return s.ChannelTypeName
}

func (s *GetQualityResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetQualityResultResponseBody) GetData() *GetQualityResultResponseBodyData {
	return s.Data
}

func (s *GetQualityResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetQualityResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetQualityResultResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetQualityResultResponseBody) SetChannelTypeName(v string) *GetQualityResultResponseBody {
	s.ChannelTypeName = &v
	return s
}

func (s *GetQualityResultResponseBody) SetCode(v string) *GetQualityResultResponseBody {
	s.Code = &v
	return s
}

func (s *GetQualityResultResponseBody) SetData(v *GetQualityResultResponseBodyData) *GetQualityResultResponseBody {
	s.Data = v
	return s
}

func (s *GetQualityResultResponseBody) SetMessage(v string) *GetQualityResultResponseBody {
	s.Message = &v
	return s
}

func (s *GetQualityResultResponseBody) SetRequestId(v string) *GetQualityResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetQualityResultResponseBody) SetSuccess(v bool) *GetQualityResultResponseBody {
	s.Success = &v
	return s
}

func (s *GetQualityResultResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQualityResultResponseBodyData struct {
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
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of data details.
	QualityResultResponseList []*GetQualityResultResponseBodyDataQualityResultResponseList `json:"QualityResultResponseList,omitempty" xml:"QualityResultResponseList,omitempty" type:"Repeated"`
	// The total number of records.
	//
	// example:
	//
	// 84
	TotalNum *int32 `json:"TotalNum,omitempty" xml:"TotalNum,omitempty"`
}

func (s GetQualityResultResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetQualityResultResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetQualityResultResponseBodyData) GetPageNo() *int32 {
	return s.PageNo
}

func (s *GetQualityResultResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetQualityResultResponseBodyData) GetQualityResultResponseList() []*GetQualityResultResponseBodyDataQualityResultResponseList {
	return s.QualityResultResponseList
}

func (s *GetQualityResultResponseBodyData) GetTotalNum() *int32 {
	return s.TotalNum
}

func (s *GetQualityResultResponseBodyData) SetPageNo(v int32) *GetQualityResultResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *GetQualityResultResponseBodyData) SetPageSize(v int32) *GetQualityResultResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetQualityResultResponseBodyData) SetQualityResultResponseList(v []*GetQualityResultResponseBodyDataQualityResultResponseList) *GetQualityResultResponseBodyData {
	s.QualityResultResponseList = v
	return s
}

func (s *GetQualityResultResponseBodyData) SetTotalNum(v int32) *GetQualityResultResponseBodyData {
	s.TotalNum = &v
	return s
}

func (s *GetQualityResultResponseBodyData) Validate() error {
	if s.QualityResultResponseList != nil {
		for _, item := range s.QualityResultResponseList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetQualityResultResponseBodyDataQualityResultResponseList struct {
	// The channel type. Valid values:
	//
	// - **1**: Hotline.
	//
	// - **2**: Online.
	//
	// example:
	//
	// 2
	ChannelType *string `json:"ChannelType,omitempty" xml:"ChannelType,omitempty"`
	// The name of the channel type.
	//
	// example:
	//
	// Online
	ChannelTypeName *string `json:"ChannelTypeName,omitempty" xml:"ChannelTypeName,omitempty"`
	// The ID of the skill group.
	//
	// example:
	//
	// 123456
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The name of the skill group.
	//
	// example:
	//
	// Automated skill group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The details of the quality inspection result, including the hit keywords and context chat information.
	//
	// example:
	//
	// null
	HitDetail *string `json:"HitDetail,omitempty" xml:"HitDetail,omitempty"`
	// Indicates whether the rule is hit.
	//
	// example:
	//
	// 1
	HitStatus *bool `json:"HitStatus,omitempty" xml:"HitStatus,omitempty"`
	// The name of the instance.
	//
	// example:
	//
	// xspace commercial service
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The name of the member.
	//
	// example:
	//
	// Anonymous member
	MemberName *string `json:"MemberName,omitempty" xml:"MemberName,omitempty"`
	// The ID of the quality inspection task.
	//
	// example:
	//
	// 15977801
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The name of the quality inspection task.
	//
	// example:
	//
	// Automated quality inspection task
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The ID of the quality inspection rule.
	//
	// example:
	//
	// 5369
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the quality inspection rule.
	//
	// example:
	//
	// Automated quality inspection rule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The ID of the customer service representative.
	//
	// example:
	//
	// 555555
	ServicerId *string `json:"ServicerId,omitempty" xml:"ServicerId,omitempty"`
	// The name of the customer service representative.
	//
	// example:
	//
	// Liu Test
	ServicerName *string `json:"ServicerName,omitempty" xml:"ServicerName,omitempty"`
	// The session ID.
	//
	// example:
	//
	// 20928756
	TouchId *string `json:"TouchId,omitempty" xml:"TouchId,omitempty"`
	// The start time of the session.
	//
	// example:
	//
	// 2020-11-26 12:11:06
	TouchStartTime *string `json:"TouchStartTime,omitempty" xml:"TouchStartTime,omitempty"`
}

func (s GetQualityResultResponseBodyDataQualityResultResponseList) String() string {
	return dara.Prettify(s)
}

func (s GetQualityResultResponseBodyDataQualityResultResponseList) GoString() string {
	return s.String()
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetChannelType() *string {
	return s.ChannelType
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetChannelTypeName() *string {
	return s.ChannelTypeName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetGroupId() *string {
	return s.GroupId
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetGroupName() *string {
	return s.GroupName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetHitDetail() *string {
	return s.HitDetail
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetHitStatus() *bool {
	return s.HitStatus
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetMemberName() *string {
	return s.MemberName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetProjectId() *string {
	return s.ProjectId
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetRuleId() *string {
	return s.RuleId
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetRuleName() *string {
	return s.RuleName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetServicerId() *string {
	return s.ServicerId
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetServicerName() *string {
	return s.ServicerName
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetTouchId() *string {
	return s.TouchId
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) GetTouchStartTime() *string {
	return s.TouchStartTime
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetChannelType(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.ChannelType = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetChannelTypeName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.ChannelTypeName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetGroupId(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.GroupId = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetGroupName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.GroupName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetHitDetail(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.HitDetail = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetHitStatus(v bool) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.HitStatus = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetInstanceName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.InstanceName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetMemberName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.MemberName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetProjectId(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.ProjectId = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetProjectName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.ProjectName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetRuleId(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.RuleId = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetRuleName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.RuleName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetServicerId(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.ServicerId = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetServicerName(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.ServicerName = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetTouchId(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.TouchId = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) SetTouchStartTime(v string) *GetQualityResultResponseBodyDataQualityResultResponseList {
	s.TouchStartTime = &v
	return s
}

func (s *GetQualityResultResponseBodyDataQualityResultResponseList) Validate() error {
	return dara.Validate(s)
}
