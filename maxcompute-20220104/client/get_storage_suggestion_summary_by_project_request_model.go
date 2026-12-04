// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionSummaryByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *GetStorageSuggestionSummaryByProjectRequest
	GetRegion() *string
	SetTenantId(v string) *GetStorageSuggestionSummaryByProjectRequest
	GetTenantId() *string
}

type GetStorageSuggestionSummaryByProjectRequest struct {
	// The MaxCompute region ID. If omitted, the region in the request context is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant in the request context is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetStorageSuggestionSummaryByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryByProjectRequest) GetRegion() *string {
	return s.Region
}

func (s *GetStorageSuggestionSummaryByProjectRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetStorageSuggestionSummaryByProjectRequest) SetRegion(v string) *GetStorageSuggestionSummaryByProjectRequest {
	s.Region = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectRequest) SetTenantId(v string) *GetStorageSuggestionSummaryByProjectRequest {
	s.TenantId = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectRequest) Validate() error {
	return dara.Validate(s)
}
