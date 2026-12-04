// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTopJobInfoShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *ListTopJobInfoShrinkRequest
	GetEndTime() *int64
	SetJobInfoType(v string) *ListTopJobInfoShrinkRequest
	GetJobInfoType() *string
	SetProjectListShrink(v string) *ListTopJobInfoShrinkRequest
	GetProjectListShrink() *string
	SetQuotaNicknameListShrink(v string) *ListTopJobInfoShrinkRequest
	GetQuotaNicknameListShrink() *string
	SetRegion(v string) *ListTopJobInfoShrinkRequest
	GetRegion() *string
	SetStartTime(v int64) *ListTopJobInfoShrinkRequest
	GetStartTime() *int64
	SetTenantId(v string) *ListTopJobInfoShrinkRequest
	GetTenantId() *string
	SetTopN(v int32) *ListTopJobInfoShrinkRequest
	GetTopN() *int32
	SetType(v string) *ListTopJobInfoShrinkRequest
	GetType() *string
}

type ListTopJobInfoShrinkRequest struct {
	// This parameter is required.
	EndTime                 *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	JobInfoType             *string `json:"jobInfoType,omitempty" xml:"jobInfoType,omitempty"`
	ProjectListShrink       *string `json:"projectList,omitempty" xml:"projectList,omitempty"`
	QuotaNicknameListShrink *string `json:"quotaNicknameList,omitempty" xml:"quotaNicknameList,omitempty"`
	Region                  *string `json:"region,omitempty" xml:"region,omitempty"`
	// This parameter is required.
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TenantId  *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	TopN      *int32  `json:"topN,omitempty" xml:"topN,omitempty"`
	Type      *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListTopJobInfoShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTopJobInfoShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTopJobInfoShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListTopJobInfoShrinkRequest) GetJobInfoType() *string {
	return s.JobInfoType
}

func (s *ListTopJobInfoShrinkRequest) GetProjectListShrink() *string {
	return s.ProjectListShrink
}

func (s *ListTopJobInfoShrinkRequest) GetQuotaNicknameListShrink() *string {
	return s.QuotaNicknameListShrink
}

func (s *ListTopJobInfoShrinkRequest) GetRegion() *string {
	return s.Region
}

func (s *ListTopJobInfoShrinkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListTopJobInfoShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListTopJobInfoShrinkRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *ListTopJobInfoShrinkRequest) GetType() *string {
	return s.Type
}

func (s *ListTopJobInfoShrinkRequest) SetEndTime(v int64) *ListTopJobInfoShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetJobInfoType(v string) *ListTopJobInfoShrinkRequest {
	s.JobInfoType = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetProjectListShrink(v string) *ListTopJobInfoShrinkRequest {
	s.ProjectListShrink = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetQuotaNicknameListShrink(v string) *ListTopJobInfoShrinkRequest {
	s.QuotaNicknameListShrink = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetRegion(v string) *ListTopJobInfoShrinkRequest {
	s.Region = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetStartTime(v int64) *ListTopJobInfoShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetTenantId(v string) *ListTopJobInfoShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetTopN(v int32) *ListTopJobInfoShrinkRequest {
	s.TopN = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) SetType(v string) *ListTopJobInfoShrinkRequest {
	s.Type = &v
	return s
}

func (s *ListTopJobInfoShrinkRequest) Validate() error {
	return dara.Validate(s)
}
