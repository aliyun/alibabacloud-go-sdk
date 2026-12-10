// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictCurrentResult interface {
	dara.Model
	String() string
	GoString() string
	SetConflictCount(v int64) *AlertTargetConflictCurrentResult
	GetConflictCount() *int64
	SetCountsByType(v *AlertTargetConflictCountsByType) *AlertTargetConflictCurrentResult
	GetCountsByType() *AlertTargetConflictCountsByType
	SetDataBasis(v string) *AlertTargetConflictCurrentResult
	GetDataBasis() *string
	SetPublishedAt(v string) *AlertTargetConflictCurrentResult
	GetPublishedAt() *string
	SetQualityIssueCount(v int64) *AlertTargetConflictCurrentResult
	GetQualityIssueCount() *int64
	SetReadCompletedAt(v string) *AlertTargetConflictCurrentResult
	GetReadCompletedAt() *string
	SetReadStartedAt(v string) *AlertTargetConflictCurrentResult
	GetReadStartedAt() *string
	SetResultVersion(v string) *AlertTargetConflictCurrentResult
	GetResultVersion() *string
	SetRuleVersion(v string) *AlertTargetConflictCurrentResult
	GetRuleVersion() *string
	SetScope(v *AlertTargetConflictScope) *AlertTargetConflictCurrentResult
	GetScope() *AlertTargetConflictScope
}

type AlertTargetConflictCurrentResult struct {
	// The number of deduplicated conflicts by target identity in the current successful result. A value of zero does not indicate the absence of quality prompts.
	//
	// example:
	//
	// 12
	ConflictCount *int64 `json:"conflictCount,omitempty" xml:"conflictCount,omitempty"`
	// The number of deduplicated conflicts calculated separately for the four object types, without aggregating comparison pairs and conflict tags.
	CountsByType *AlertTargetConflictCountsByType `json:"countsByType,omitempty" xml:"countsByType,omitempty"`
	// The data basis. CURRENT_UNIFIED_DB_AT_DETECTION indicates the unified database read during detection execution, rather than a historical dry run or the current configuration for each query.
	//
	// example:
	//
	// CURRENT_UNIFIED_DB_AT_DETECTION
	DataBasis *string `json:"dataBasis,omitempty" xml:"dataBasis,omitempty"`
	// The time when this result was atomically published in ISO 8601 format, including the time zone.
	//
	// example:
	//
	// 2026-11-17T17:02:10+08:00
	PublishedAt *string `json:"publishedAt,omitempty" xml:"publishedAt,omitempty"`
	// The total number of configuration quality prompts independent of content conflicts. You can retrieve these prompts by paginating through the CONFIG_QUALITY list.
	//
	// example:
	//
	// 3
	QualityIssueCount *int64 `json:"qualityIssueCount,omitempty" xml:"qualityIssueCount,omitempty"`
	// The end time of the read interval for the current round in ISO 8601 format, including the time zone. A single instantaneous snapshot for the entire account is not guaranteed.
	//
	// example:
	//
	// 2026-11-17T17:02:07+08:00
	ReadCompletedAt *string `json:"readCompletedAt,omitempty" xml:"readCompletedAt,omitempty"`
	// The start time of the read interval for the current round in ISO 8601 format, including the time zone.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	ReadStartedAt *string `json:"readStartedAt,omitempty" xml:"readStartedAt,omitempty"`
	// The opaque version of the latest successfully published result. It can only match the current result and cannot be used for historical browsing.
	//
	// example:
	//
	// example-d2
	ResultVersion *string `json:"resultVersion,omitempty" xml:"resultVersion,omitempty"`
	// The fixed comparison rule version that generated this successful result.
	//
	// example:
	//
	// compare-rule-2026-11-01
	RuleVersion *string `json:"ruleVersion,omitempty" xml:"ruleVersion,omitempty"`
	// The detection scope. The fixed scope for the current phase is CMS/ARMS compared against OBS. sourceSystems and objectTypes are string arrays, and the two scope markers are Boolean values, excluding scheduling.
	Scope *AlertTargetConflictScope `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s AlertTargetConflictCurrentResult) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictCurrentResult) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictCurrentResult) GetConflictCount() *int64 {
	return s.ConflictCount
}

func (s *AlertTargetConflictCurrentResult) GetCountsByType() *AlertTargetConflictCountsByType {
	return s.CountsByType
}

func (s *AlertTargetConflictCurrentResult) GetDataBasis() *string {
	return s.DataBasis
}

func (s *AlertTargetConflictCurrentResult) GetPublishedAt() *string {
	return s.PublishedAt
}

func (s *AlertTargetConflictCurrentResult) GetQualityIssueCount() *int64 {
	return s.QualityIssueCount
}

func (s *AlertTargetConflictCurrentResult) GetReadCompletedAt() *string {
	return s.ReadCompletedAt
}

func (s *AlertTargetConflictCurrentResult) GetReadStartedAt() *string {
	return s.ReadStartedAt
}

func (s *AlertTargetConflictCurrentResult) GetResultVersion() *string {
	return s.ResultVersion
}

func (s *AlertTargetConflictCurrentResult) GetRuleVersion() *string {
	return s.RuleVersion
}

func (s *AlertTargetConflictCurrentResult) GetScope() *AlertTargetConflictScope {
	return s.Scope
}

func (s *AlertTargetConflictCurrentResult) SetConflictCount(v int64) *AlertTargetConflictCurrentResult {
	s.ConflictCount = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetCountsByType(v *AlertTargetConflictCountsByType) *AlertTargetConflictCurrentResult {
	s.CountsByType = v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetDataBasis(v string) *AlertTargetConflictCurrentResult {
	s.DataBasis = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetPublishedAt(v string) *AlertTargetConflictCurrentResult {
	s.PublishedAt = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetQualityIssueCount(v int64) *AlertTargetConflictCurrentResult {
	s.QualityIssueCount = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetReadCompletedAt(v string) *AlertTargetConflictCurrentResult {
	s.ReadCompletedAt = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetReadStartedAt(v string) *AlertTargetConflictCurrentResult {
	s.ReadStartedAt = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetResultVersion(v string) *AlertTargetConflictCurrentResult {
	s.ResultVersion = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetRuleVersion(v string) *AlertTargetConflictCurrentResult {
	s.RuleVersion = &v
	return s
}

func (s *AlertTargetConflictCurrentResult) SetScope(v *AlertTargetConflictScope) *AlertTargetConflictCurrentResult {
	s.Scope = v
	return s
}

func (s *AlertTargetConflictCurrentResult) Validate() error {
	if s.CountsByType != nil {
		if err := s.CountsByType.Validate(); err != nil {
			return err
		}
	}
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	return nil
}
