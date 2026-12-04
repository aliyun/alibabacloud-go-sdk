// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *GetStorageSuggestionSummaryRequest
	GetRegion() *string
	SetTenantId(v string) *GetStorageSuggestionSummaryRequest
	GetTenantId() *string
}

type GetStorageSuggestionSummaryRequest struct {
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

func (s GetStorageSuggestionSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryRequest) GetRegion() *string {
	return s.Region
}

func (s *GetStorageSuggestionSummaryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetStorageSuggestionSummaryRequest) SetRegion(v string) *GetStorageSuggestionSummaryRequest {
	s.Region = &v
	return s
}

func (s *GetStorageSuggestionSummaryRequest) SetTenantId(v string) *GetStorageSuggestionSummaryRequest {
	s.TenantId = &v
	return s
}

func (s *GetStorageSuggestionSummaryRequest) Validate() error {
	return dara.Validate(s)
}
