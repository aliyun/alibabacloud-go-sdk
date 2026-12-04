// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobSummaryByPreComputeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *GetJobSummaryByPreComputeRequest
	GetBody() *string
	SetRegion(v string) *GetJobSummaryByPreComputeRequest
	GetRegion() *string
	SetTenantId(v string) *GetJobSummaryByPreComputeRequest
	GetTenantId() *string
}

type GetJobSummaryByPreComputeRequest struct {
	Body     *string `json:"body,omitempty" xml:"body,omitempty"`
	Region   *string `json:"region,omitempty" xml:"region,omitempty"`
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetJobSummaryByPreComputeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetJobSummaryByPreComputeRequest) GoString() string {
	return s.String()
}

func (s *GetJobSummaryByPreComputeRequest) GetBody() *string {
	return s.Body
}

func (s *GetJobSummaryByPreComputeRequest) GetRegion() *string {
	return s.Region
}

func (s *GetJobSummaryByPreComputeRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetJobSummaryByPreComputeRequest) SetBody(v string) *GetJobSummaryByPreComputeRequest {
	s.Body = &v
	return s
}

func (s *GetJobSummaryByPreComputeRequest) SetRegion(v string) *GetJobSummaryByPreComputeRequest {
	s.Region = &v
	return s
}

func (s *GetJobSummaryByPreComputeRequest) SetTenantId(v string) *GetJobSummaryByPreComputeRequest {
	s.TenantId = &v
	return s
}

func (s *GetJobSummaryByPreComputeRequest) Validate() error {
	return dara.Validate(s)
}
