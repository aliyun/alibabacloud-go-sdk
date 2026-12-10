// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQualityResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannelType(v string) *GetQualityResultRequest
	GetChannelType() *string
	SetGroupIds(v []*int64) *GetQualityResultRequest
	GetGroupIds() []*int64
	SetHitStatus(v int32) *GetQualityResultRequest
	GetHitStatus() *int32
	SetInstanceId(v string) *GetQualityResultRequest
	GetInstanceId() *string
	SetPageNo(v int32) *GetQualityResultRequest
	GetPageNo() *int32
	SetPageSize(v int32) *GetQualityResultRequest
	GetPageSize() *int32
	SetProjectIds(v []*int64) *GetQualityResultRequest
	GetProjectIds() []*int64
	SetQualityRuleIds(v []*int64) *GetQualityResultRequest
	GetQualityRuleIds() []*int64
	SetTouchEndTime(v string) *GetQualityResultRequest
	GetTouchEndTime() *string
	SetTouchStartTime(v string) *GetQualityResultRequest
	GetTouchStartTime() *string
}

type GetQualityResultRequest struct {
	// The channel type. Valid values:
	//
	// - **online**: Online.
	//
	// - **hotline**: Hotline.
	//
	// example:
	//
	// online
	ChannelType *string `json:"ChannelType,omitempty" xml:"ChannelType,omitempty"`
	// The IDs of the skill groups.
	GroupIds []*int64 `json:"GroupIds,omitempty" xml:"GroupIds,omitempty" type:"Repeated"`
	// The hit status. Valid values:
	//
	// - **0**: Not hit.
	//
	// - **1**: Hit.
	//
	// example:
	//
	// 1
	HitStatus *int32 `json:"HitStatus,omitempty" xml:"HitStatus,omitempty"`
	// Instance ID of the AICCS instance. You can obtain instance ID from the Artificial Intelligence Cloud Call Service console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The current page number. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The IDs of the quality inspection tasks.
	ProjectIds []*int64 `json:"ProjectIds,omitempty" xml:"ProjectIds,omitempty" type:"Repeated"`
	// The IDs of the quality inspection rules.
	QualityRuleIds []*int64 `json:"QualityRuleIds,omitempty" xml:"QualityRuleIds,omitempty" type:"Repeated"`
	// The end time of the session.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2020-04-18 16:04:20
	TouchEndTime *string `json:"TouchEndTime,omitempty" xml:"TouchEndTime,omitempty"`
	// The start time of the session.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2020-11-18 16:02:20
	TouchStartTime *string `json:"TouchStartTime,omitempty" xml:"TouchStartTime,omitempty"`
}

func (s GetQualityResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetQualityResultRequest) GoString() string {
	return s.String()
}

func (s *GetQualityResultRequest) GetChannelType() *string {
	return s.ChannelType
}

func (s *GetQualityResultRequest) GetGroupIds() []*int64 {
	return s.GroupIds
}

func (s *GetQualityResultRequest) GetHitStatus() *int32 {
	return s.HitStatus
}

func (s *GetQualityResultRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetQualityResultRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *GetQualityResultRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetQualityResultRequest) GetProjectIds() []*int64 {
	return s.ProjectIds
}

func (s *GetQualityResultRequest) GetQualityRuleIds() []*int64 {
	return s.QualityRuleIds
}

func (s *GetQualityResultRequest) GetTouchEndTime() *string {
	return s.TouchEndTime
}

func (s *GetQualityResultRequest) GetTouchStartTime() *string {
	return s.TouchStartTime
}

func (s *GetQualityResultRequest) SetChannelType(v string) *GetQualityResultRequest {
	s.ChannelType = &v
	return s
}

func (s *GetQualityResultRequest) SetGroupIds(v []*int64) *GetQualityResultRequest {
	s.GroupIds = v
	return s
}

func (s *GetQualityResultRequest) SetHitStatus(v int32) *GetQualityResultRequest {
	s.HitStatus = &v
	return s
}

func (s *GetQualityResultRequest) SetInstanceId(v string) *GetQualityResultRequest {
	s.InstanceId = &v
	return s
}

func (s *GetQualityResultRequest) SetPageNo(v int32) *GetQualityResultRequest {
	s.PageNo = &v
	return s
}

func (s *GetQualityResultRequest) SetPageSize(v int32) *GetQualityResultRequest {
	s.PageSize = &v
	return s
}

func (s *GetQualityResultRequest) SetProjectIds(v []*int64) *GetQualityResultRequest {
	s.ProjectIds = v
	return s
}

func (s *GetQualityResultRequest) SetQualityRuleIds(v []*int64) *GetQualityResultRequest {
	s.QualityRuleIds = v
	return s
}

func (s *GetQualityResultRequest) SetTouchEndTime(v string) *GetQualityResultRequest {
	s.TouchEndTime = &v
	return s
}

func (s *GetQualityResultRequest) SetTouchStartTime(v string) *GetQualityResultRequest {
	s.TouchStartTime = &v
	return s
}

func (s *GetQualityResultRequest) Validate() error {
	return dara.Validate(s)
}
