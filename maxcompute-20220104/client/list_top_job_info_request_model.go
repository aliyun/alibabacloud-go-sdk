// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTopJobInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *ListTopJobInfoRequest
	GetEndTime() *int64
	SetJobInfoType(v string) *ListTopJobInfoRequest
	GetJobInfoType() *string
	SetProjectList(v []*string) *ListTopJobInfoRequest
	GetProjectList() []*string
	SetQuotaNicknameList(v []*string) *ListTopJobInfoRequest
	GetQuotaNicknameList() []*string
	SetRegion(v string) *ListTopJobInfoRequest
	GetRegion() *string
	SetStartTime(v int64) *ListTopJobInfoRequest
	GetStartTime() *int64
	SetTenantId(v string) *ListTopJobInfoRequest
	GetTenantId() *string
	SetTopN(v int32) *ListTopJobInfoRequest
	GetTopN() *int32
	SetType(v string) *ListTopJobInfoRequest
	GetType() *string
}

type ListTopJobInfoRequest struct {
	// This parameter is required.
	EndTime           *int64    `json:"endTime,omitempty" xml:"endTime,omitempty"`
	JobInfoType       *string   `json:"jobInfoType,omitempty" xml:"jobInfoType,omitempty"`
	ProjectList       []*string `json:"projectList,omitempty" xml:"projectList,omitempty" type:"Repeated"`
	QuotaNicknameList []*string `json:"quotaNicknameList,omitempty" xml:"quotaNicknameList,omitempty" type:"Repeated"`
	Region            *string   `json:"region,omitempty" xml:"region,omitempty"`
	// This parameter is required.
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	TenantId  *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	TopN      *int32  `json:"topN,omitempty" xml:"topN,omitempty"`
	Type      *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListTopJobInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTopJobInfoRequest) GoString() string {
	return s.String()
}

func (s *ListTopJobInfoRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListTopJobInfoRequest) GetJobInfoType() *string {
	return s.JobInfoType
}

func (s *ListTopJobInfoRequest) GetProjectList() []*string {
	return s.ProjectList
}

func (s *ListTopJobInfoRequest) GetQuotaNicknameList() []*string {
	return s.QuotaNicknameList
}

func (s *ListTopJobInfoRequest) GetRegion() *string {
	return s.Region
}

func (s *ListTopJobInfoRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListTopJobInfoRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListTopJobInfoRequest) GetTopN() *int32 {
	return s.TopN
}

func (s *ListTopJobInfoRequest) GetType() *string {
	return s.Type
}

func (s *ListTopJobInfoRequest) SetEndTime(v int64) *ListTopJobInfoRequest {
	s.EndTime = &v
	return s
}

func (s *ListTopJobInfoRequest) SetJobInfoType(v string) *ListTopJobInfoRequest {
	s.JobInfoType = &v
	return s
}

func (s *ListTopJobInfoRequest) SetProjectList(v []*string) *ListTopJobInfoRequest {
	s.ProjectList = v
	return s
}

func (s *ListTopJobInfoRequest) SetQuotaNicknameList(v []*string) *ListTopJobInfoRequest {
	s.QuotaNicknameList = v
	return s
}

func (s *ListTopJobInfoRequest) SetRegion(v string) *ListTopJobInfoRequest {
	s.Region = &v
	return s
}

func (s *ListTopJobInfoRequest) SetStartTime(v int64) *ListTopJobInfoRequest {
	s.StartTime = &v
	return s
}

func (s *ListTopJobInfoRequest) SetTenantId(v string) *ListTopJobInfoRequest {
	s.TenantId = &v
	return s
}

func (s *ListTopJobInfoRequest) SetTopN(v int32) *ListTopJobInfoRequest {
	s.TopN = &v
	return s
}

func (s *ListTopJobInfoRequest) SetType(v string) *ListTopJobInfoRequest {
	s.Type = &v
	return s
}

func (s *ListTopJobInfoRequest) Validate() error {
	return dara.Validate(s)
}
