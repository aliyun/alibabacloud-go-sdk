// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionEstimateSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDayToLongTerm(v int32) *GetStorageSuggestionEstimateSummaryRequest
	GetDayToLongTerm() *int32
	SetDayToLowFrequency(v int32) *GetStorageSuggestionEstimateSummaryRequest
	GetDayToLowFrequency() *int32
	SetRegion(v string) *GetStorageSuggestionEstimateSummaryRequest
	GetRegion() *string
	SetTenantId(v string) *GetStorageSuggestionEstimateSummaryRequest
	GetTenantId() *string
}

type GetStorageSuggestionEstimateSummaryRequest struct {
	// The number of days of inactivity before data is transitioned to long-term storage. A value of -1 indicates that this rule is disabled. At least one rule must be enabled for estimation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 180
	DayToLongTerm *int32 `json:"dayToLongTerm,omitempty" xml:"dayToLongTerm,omitempty"`
	// The number of days of inactivity before data is transitioned to infrequent access storage. A value of -1 indicates that this rule is disabled. If both rules are enabled, the long-term threshold must be greater than the infrequent access threshold.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30
	DayToLowFrequency *int32 `json:"dayToLowFrequency,omitempty" xml:"dayToLowFrequency,omitempty"`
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

func (s GetStorageSuggestionEstimateSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateSummaryRequest) GetDayToLongTerm() *int32 {
	return s.DayToLongTerm
}

func (s *GetStorageSuggestionEstimateSummaryRequest) GetDayToLowFrequency() *int32 {
	return s.DayToLowFrequency
}

func (s *GetStorageSuggestionEstimateSummaryRequest) GetRegion() *string {
	return s.Region
}

func (s *GetStorageSuggestionEstimateSummaryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetStorageSuggestionEstimateSummaryRequest) SetDayToLongTerm(v int32) *GetStorageSuggestionEstimateSummaryRequest {
	s.DayToLongTerm = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryRequest) SetDayToLowFrequency(v int32) *GetStorageSuggestionEstimateSummaryRequest {
	s.DayToLowFrequency = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryRequest) SetRegion(v string) *GetStorageSuggestionEstimateSummaryRequest {
	s.Region = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryRequest) SetTenantId(v string) *GetStorageSuggestionEstimateSummaryRequest {
	s.TenantId = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryRequest) Validate() error {
	return dara.Validate(s)
}
