// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobAnalyzeQuotaDistributionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetJobAnalyzeQuotaDistributionRequest
	GetInstanceId() *string
	SetProject(v string) *GetJobAnalyzeQuotaDistributionRequest
	GetProject() *string
	SetQuotaNickname(v string) *GetJobAnalyzeQuotaDistributionRequest
	GetQuotaNickname() *string
	SetRegion(v string) *GetJobAnalyzeQuotaDistributionRequest
	GetRegion() *string
	SetTenantId(v string) *GetJobAnalyzeQuotaDistributionRequest
	GetTenantId() *string
	SetTimestamp(v int64) *GetJobAnalyzeQuotaDistributionRequest
	GetTimestamp() *int64
}

type GetJobAnalyzeQuotaDistributionRequest struct {
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	Project    *string `json:"project,omitempty" xml:"project,omitempty"`
	// This parameter is required.
	QuotaNickname *string `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	Region        *string `json:"region,omitempty" xml:"region,omitempty"`
	TenantId      *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// This parameter is required.
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionRequest) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetJobAnalyzeQuotaDistributionRequest) GetProject() *string {
	return s.Project
}

func (s *GetJobAnalyzeQuotaDistributionRequest) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *GetJobAnalyzeQuotaDistributionRequest) GetRegion() *string {
	return s.Region
}

func (s *GetJobAnalyzeQuotaDistributionRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetJobAnalyzeQuotaDistributionRequest) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *GetJobAnalyzeQuotaDistributionRequest) SetInstanceId(v string) *GetJobAnalyzeQuotaDistributionRequest {
	s.InstanceId = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionRequest) SetProject(v string) *GetJobAnalyzeQuotaDistributionRequest {
	s.Project = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionRequest) SetQuotaNickname(v string) *GetJobAnalyzeQuotaDistributionRequest {
	s.QuotaNickname = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionRequest) SetRegion(v string) *GetJobAnalyzeQuotaDistributionRequest {
	s.Region = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionRequest) SetTenantId(v string) *GetJobAnalyzeQuotaDistributionRequest {
	s.TenantId = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionRequest) SetTimestamp(v int64) *GetJobAnalyzeQuotaDistributionRequest {
	s.Timestamp = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionRequest) Validate() error {
	return dara.Validate(s)
}
