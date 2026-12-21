// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryEntityPortraitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDimension(v string) *QueryEntityPortraitRequest
	GetDimension() *string
	SetLookbackDays(v int32) *QueryEntityPortraitRequest
	GetLookbackDays() *int32
	SetNeedRawEvidence(v bool) *QueryEntityPortraitRequest
	GetNeedRawEvidence() *bool
	SetStrictTimeFilter(v bool) *QueryEntityPortraitRequest
	GetStrictTimeFilter() *bool
	SetSymptom(v string) *QueryEntityPortraitRequest
	GetSymptom() *string
	SetTokenBudget(v int32) *QueryEntityPortraitRequest
	GetTokenBudget() *int32
}

type QueryEntityPortraitRequest struct {
	// Restricts retrieval to a single cognitive dimension. Valid values: user_input, infrastructure, compute, workload, delivery, dependency, security, resilience, and observability.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The number of days to look back. Default value: 90.
	//
	// example:
	//
	// 90
	LookbackDays *int32 `json:"lookbackDays,omitempty" xml:"lookbackDays,omitempty"`
	// Specifies whether to return raw evidence chunks.
	//
	// example:
	//
	// false
	NeedRawEvidence *bool `json:"needRawEvidence,omitempty" xml:"needRawEvidence,omitempty"`
	// Specifies whether to truncate results by time. If set to true, results are truncated by time. By default, results are only weighted by time sorting.
	//
	// example:
	//
	// false
	StrictTimeFilter *bool `json:"strictTimeFilter,omitempty" xml:"strictTimeFilter,omitempty"`
	// The observed anomaly or issue to investigate.
	//
	// This parameter is required.
	//
	// example:
	//
	// Pods remain in the Pending state after the node pool is elastically scaled out
	Symptom *string `json:"symptom,omitempty" xml:"symptom,omitempty"`
	// The token budget for the evidence text. Default value: 1500.
	//
	// example:
	//
	// 1500
	TokenBudget *int32 `json:"tokenBudget,omitempty" xml:"tokenBudget,omitempty"`
}

func (s QueryEntityPortraitRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryEntityPortraitRequest) GoString() string {
	return s.String()
}

func (s *QueryEntityPortraitRequest) GetDimension() *string {
	return s.Dimension
}

func (s *QueryEntityPortraitRequest) GetLookbackDays() *int32 {
	return s.LookbackDays
}

func (s *QueryEntityPortraitRequest) GetNeedRawEvidence() *bool {
	return s.NeedRawEvidence
}

func (s *QueryEntityPortraitRequest) GetStrictTimeFilter() *bool {
	return s.StrictTimeFilter
}

func (s *QueryEntityPortraitRequest) GetSymptom() *string {
	return s.Symptom
}

func (s *QueryEntityPortraitRequest) GetTokenBudget() *int32 {
	return s.TokenBudget
}

func (s *QueryEntityPortraitRequest) SetDimension(v string) *QueryEntityPortraitRequest {
	s.Dimension = &v
	return s
}

func (s *QueryEntityPortraitRequest) SetLookbackDays(v int32) *QueryEntityPortraitRequest {
	s.LookbackDays = &v
	return s
}

func (s *QueryEntityPortraitRequest) SetNeedRawEvidence(v bool) *QueryEntityPortraitRequest {
	s.NeedRawEvidence = &v
	return s
}

func (s *QueryEntityPortraitRequest) SetStrictTimeFilter(v bool) *QueryEntityPortraitRequest {
	s.StrictTimeFilter = &v
	return s
}

func (s *QueryEntityPortraitRequest) SetSymptom(v string) *QueryEntityPortraitRequest {
	s.Symptom = &v
	return s
}

func (s *QueryEntityPortraitRequest) SetTokenBudget(v int32) *QueryEntityPortraitRequest {
	s.TokenBudget = &v
	return s
}

func (s *QueryEntityPortraitRequest) Validate() error {
	return dara.Validate(s)
}
