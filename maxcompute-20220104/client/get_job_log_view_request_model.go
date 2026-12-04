// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobLogViewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectName(v string) *GetJobLogViewRequest
	GetProjectName() *string
	SetRegion(v string) *GetJobLogViewRequest
	GetRegion() *string
	SetTenantId(v string) *GetJobLogViewRequest
	GetTenantId() *string
}

type GetJobLogViewRequest struct {
	// This parameter is required.
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	Region      *string `json:"region,omitempty" xml:"region,omitempty"`
	TenantId    *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetJobLogViewRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobLogViewRequest) GoString() string {
	return s.String()
}

func (s *GetJobLogViewRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetJobLogViewRequest) GetRegion() *string {
	return s.Region
}

func (s *GetJobLogViewRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetJobLogViewRequest) SetProjectName(v string) *GetJobLogViewRequest {
	s.ProjectName = &v
	return s
}

func (s *GetJobLogViewRequest) SetRegion(v string) *GetJobLogViewRequest {
	s.Region = &v
	return s
}

func (s *GetJobLogViewRequest) SetTenantId(v string) *GetJobLogViewRequest {
	s.TenantId = &v
	return s
}

func (s *GetJobLogViewRequest) Validate() error {
	return dara.Validate(s)
}
