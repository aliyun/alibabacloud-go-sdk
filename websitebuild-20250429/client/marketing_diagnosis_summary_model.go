// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarketingDiagnosisSummary interface {
	dara.Model
	String() string
	GoString() string
	SetBrandMentionRate(v float64) *MarketingDiagnosisSummary
	GetBrandMentionRate() *float64
	SetBrandName(v string) *MarketingDiagnosisSummary
	GetBrandName() *string
	SetCompletedAt(v int64) *MarketingDiagnosisSummary
	GetCompletedAt() *int64
	SetDiagnosisId(v string) *MarketingDiagnosisSummary
	GetDiagnosisId() *string
	SetTargetUrl(v string) *MarketingDiagnosisSummary
	GetTargetUrl() *string
	SetTaskId(v string) *MarketingDiagnosisSummary
	GetTaskId() *string
}

type MarketingDiagnosisSummary struct {
	// The brand mention rate, as a percentage from 0 to 100, where 25 indicates 25%. This field is empty when the value is missing.
	//
	// example:
	//
	// 0.42
	BrandMentionRate *float64 `json:"BrandMentionRate,omitempty" xml:"BrandMentionRate,omitempty"`
	// The brand name used for analysis or diagnosis.
	//
	// example:
	//
	// Example Technology
	BrandName *string `json:"BrandName,omitempty" xml:"BrandName,omitempty"`
	// The diagnosis completion time, as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795658460000
	CompletedAt *int64 `json:"CompletedAt,omitempty" xml:"CompletedAt,omitempty"`
	// The ID of the diagnosis record.
	//
	// example:
	//
	// diagnosis_example001
	DiagnosisId *string `json:"DiagnosisId,omitempty" xml:"DiagnosisId,omitempty"`
	// The web address of the diagnosis target.
	//
	// example:
	//
	// https://example.com/
	TargetUrl *string `json:"TargetUrl,omitempty" xml:"TargetUrl,omitempty"`
	// The task ID used to query the processing progress.
	//
	// example:
	//
	// bwb_example001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s MarketingDiagnosisSummary) String() string {
	return dara.Prettify(s)
}

func (s MarketingDiagnosisSummary) GoString() string {
	return s.String()
}

func (s *MarketingDiagnosisSummary) GetBrandMentionRate() *float64 {
	return s.BrandMentionRate
}

func (s *MarketingDiagnosisSummary) GetBrandName() *string {
	return s.BrandName
}

func (s *MarketingDiagnosisSummary) GetCompletedAt() *int64 {
	return s.CompletedAt
}

func (s *MarketingDiagnosisSummary) GetDiagnosisId() *string {
	return s.DiagnosisId
}

func (s *MarketingDiagnosisSummary) GetTargetUrl() *string {
	return s.TargetUrl
}

func (s *MarketingDiagnosisSummary) GetTaskId() *string {
	return s.TaskId
}

func (s *MarketingDiagnosisSummary) SetBrandMentionRate(v float64) *MarketingDiagnosisSummary {
	s.BrandMentionRate = &v
	return s
}

func (s *MarketingDiagnosisSummary) SetBrandName(v string) *MarketingDiagnosisSummary {
	s.BrandName = &v
	return s
}

func (s *MarketingDiagnosisSummary) SetCompletedAt(v int64) *MarketingDiagnosisSummary {
	s.CompletedAt = &v
	return s
}

func (s *MarketingDiagnosisSummary) SetDiagnosisId(v string) *MarketingDiagnosisSummary {
	s.DiagnosisId = &v
	return s
}

func (s *MarketingDiagnosisSummary) SetTargetUrl(v string) *MarketingDiagnosisSummary {
	s.TargetUrl = &v
	return s
}

func (s *MarketingDiagnosisSummary) SetTaskId(v string) *MarketingDiagnosisSummary {
	s.TaskId = &v
	return s
}

func (s *MarketingDiagnosisSummary) Validate() error {
	return dara.Validate(s)
}
