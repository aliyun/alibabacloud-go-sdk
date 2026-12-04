// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobAnalyzeQuotaUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetJobAnalyzeQuotaUsageRequest
	GetInstanceId() *string
	SetProject(v string) *GetJobAnalyzeQuotaUsageRequest
	GetProject() *string
	SetRegion(v string) *GetJobAnalyzeQuotaUsageRequest
	GetRegion() *string
	SetTenantId(v string) *GetJobAnalyzeQuotaUsageRequest
	GetTenantId() *string
}

type GetJobAnalyzeQuotaUsageRequest struct {
	// This parameter is required.
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// This parameter is required.
	Project  *string `json:"project,omitempty" xml:"project,omitempty"`
	Region   *string `json:"region,omitempty" xml:"region,omitempty"`
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetJobAnalyzeQuotaUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaUsageRequest) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaUsageRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetJobAnalyzeQuotaUsageRequest) GetProject() *string {
	return s.Project
}

func (s *GetJobAnalyzeQuotaUsageRequest) GetRegion() *string {
	return s.Region
}

func (s *GetJobAnalyzeQuotaUsageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetJobAnalyzeQuotaUsageRequest) SetInstanceId(v string) *GetJobAnalyzeQuotaUsageRequest {
	s.InstanceId = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageRequest) SetProject(v string) *GetJobAnalyzeQuotaUsageRequest {
	s.Project = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageRequest) SetRegion(v string) *GetJobAnalyzeQuotaUsageRequest {
	s.Region = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageRequest) SetTenantId(v string) *GetJobAnalyzeQuotaUsageRequest {
	s.TenantId = &v
	return s
}

func (s *GetJobAnalyzeQuotaUsageRequest) Validate() error {
	return dara.Validate(s)
}
