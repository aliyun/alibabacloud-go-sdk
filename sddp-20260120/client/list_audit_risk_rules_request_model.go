// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuditRiskRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlarmSource(v string) *ListAuditRiskRulesRequest
	GetAlarmSource() *string
	SetCurrentPage(v int32) *ListAuditRiskRulesRequest
	GetCurrentPage() *int32
	SetHandleEndTime(v int64) *ListAuditRiskRulesRequest
	GetHandleEndTime() *int64
	SetHandleStartTime(v int64) *ListAuditRiskRulesRequest
	GetHandleStartTime() *int64
	SetHandleStatus(v string) *ListAuditRiskRulesRequest
	GetHandleStatus() *string
	SetInstanceId(v string) *ListAuditRiskRulesRequest
	GetInstanceId() *string
	SetPageSize(v int32) *ListAuditRiskRulesRequest
	GetPageSize() *int32
	SetProductCode(v string) *ListAuditRiskRulesRequest
	GetProductCode() *string
	SetRuleCategoryId(v int32) *ListAuditRiskRulesRequest
	GetRuleCategoryId() *int32
	SetRuleCategoryIds(v string) *ListAuditRiskRulesRequest
	GetRuleCategoryIds() *string
	SetRuleId(v int64) *ListAuditRiskRulesRequest
	GetRuleId() *int64
	SetRuleName(v string) *ListAuditRiskRulesRequest
	GetRuleName() *string
	SetWarnLevel(v int32) *ListAuditRiskRulesRequest
	GetWarnLevel() *int32
	SetWarnLevelName(v string) *ListAuditRiskRulesRequest
	GetWarnLevelName() *string
}

type ListAuditRiskRulesRequest struct {
	// The alert source used for filtering. Valid values: `DSC` (audit alerts) and `DSC_SLOW_SQL` (slow query logs).
	//
	// example:
	//
	// DSC
	AlarmSource *string `json:"AlarmSource,omitempty" xml:"AlarmSource,omitempty"`
	// The page number to query. The starting value and default value are both `1`.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time for filtering by handling time. The value is a UNIX timestamp in milliseconds. Only records with a handling time less than this value are matched.
	//
	// example:
	//
	// 1794441600000
	HandleEndTime *int64 `json:"HandleEndTime,omitempty" xml:"HandleEndTime,omitempty"`
	// The start time for filtering by handling time. The value is a UNIX timestamp in milliseconds. Only records with a handling time greater than or equal to this value are matched.
	//
	// example:
	//
	// 1794355200000
	HandleStartTime *int64 `json:"HandleStartTime,omitempty" xml:"HandleStartTime,omitempty"`
	// The risk handling status used for filtering. Valid values: `UNPROCESSED` (unhandled), `PROCESSING` (handling), `PROCESSED` (handled), `PART_PROCESSED` (partially handled), and `FAIL_PROCESSED` (handling failed).
	//
	// example:
	//
	// PROCESSED
	HandleStatus *string `json:"HandleStatus,omitempty" xml:"HandleStatus,omitempty"`
	// The ID of the asset instance used for filtering.
	//
	// example:
	//
	// rm-2ze1abcdefgh****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The number of rule records returned per page. Default value: `10`. Maximum value: `50`.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The code of the cloud service used for filtering. Valid values: `ODPS`, `OSS`, `ADS`, `OTS`, `RDS`, `SelfDB`, `DRDS`, `POLARDB`, `GPDB`, `OB`, `MongoDB`, `PPAS`, `DataHub`, `CDP`, `DbAudit`, `DataWorks`, `Redis`, `Dataphin`, `PolarDBX2`, `SLS`, `CPFS`, `Lindorm`, `AiAgent`, and `NAS`.
	//
	// example:
	//
	// ODPS
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The ID of the rule category used for filtering.
	//
	// example:
	//
	// 9
	RuleCategoryId *int32 `json:"RuleCategoryId,omitempty" xml:"RuleCategoryId,omitempty"`
	// The IDs of the rule categories used for filtering. Separate multiple IDs with commas (`,`). Example: `14,9`.
	//
	// example:
	//
	// 14,9
	RuleCategoryIds *string `json:"RuleCategoryIds,omitempty" xml:"RuleCategoryIds,omitempty"`
	// The ID of the audit risk rule to query.
	//
	// example:
	//
	// 10001
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the audit risk rule used for filtering. Fuzzy search is supported.
	//
	// example:
	//
	// Anomalous operation
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The risk level code used for filtering. Valid values: `1` (low risk), `2` (medium risk), and `3` (high risk).
	//
	// example:
	//
	// 3
	WarnLevel *int32 `json:"WarnLevel,omitempty" xml:"WarnLevel,omitempty"`
	// The English name of the risk level used for filtering. Valid values: `Low` (low risk), `Middle` (medium risk), and `High` (high risk).
	//
	// example:
	//
	// High
	WarnLevelName *string `json:"WarnLevelName,omitempty" xml:"WarnLevelName,omitempty"`
}

func (s ListAuditRiskRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAuditRiskRulesRequest) GoString() string {
	return s.String()
}

func (s *ListAuditRiskRulesRequest) GetAlarmSource() *string {
	return s.AlarmSource
}

func (s *ListAuditRiskRulesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAuditRiskRulesRequest) GetHandleEndTime() *int64 {
	return s.HandleEndTime
}

func (s *ListAuditRiskRulesRequest) GetHandleStartTime() *int64 {
	return s.HandleStartTime
}

func (s *ListAuditRiskRulesRequest) GetHandleStatus() *string {
	return s.HandleStatus
}

func (s *ListAuditRiskRulesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListAuditRiskRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAuditRiskRulesRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListAuditRiskRulesRequest) GetRuleCategoryId() *int32 {
	return s.RuleCategoryId
}

func (s *ListAuditRiskRulesRequest) GetRuleCategoryIds() *string {
	return s.RuleCategoryIds
}

func (s *ListAuditRiskRulesRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ListAuditRiskRulesRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ListAuditRiskRulesRequest) GetWarnLevel() *int32 {
	return s.WarnLevel
}

func (s *ListAuditRiskRulesRequest) GetWarnLevelName() *string {
	return s.WarnLevelName
}

func (s *ListAuditRiskRulesRequest) SetAlarmSource(v string) *ListAuditRiskRulesRequest {
	s.AlarmSource = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetCurrentPage(v int32) *ListAuditRiskRulesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetHandleEndTime(v int64) *ListAuditRiskRulesRequest {
	s.HandleEndTime = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetHandleStartTime(v int64) *ListAuditRiskRulesRequest {
	s.HandleStartTime = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetHandleStatus(v string) *ListAuditRiskRulesRequest {
	s.HandleStatus = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetInstanceId(v string) *ListAuditRiskRulesRequest {
	s.InstanceId = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetPageSize(v int32) *ListAuditRiskRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetProductCode(v string) *ListAuditRiskRulesRequest {
	s.ProductCode = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetRuleCategoryId(v int32) *ListAuditRiskRulesRequest {
	s.RuleCategoryId = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetRuleCategoryIds(v string) *ListAuditRiskRulesRequest {
	s.RuleCategoryIds = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetRuleId(v int64) *ListAuditRiskRulesRequest {
	s.RuleId = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetRuleName(v string) *ListAuditRiskRulesRequest {
	s.RuleName = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetWarnLevel(v int32) *ListAuditRiskRulesRequest {
	s.WarnLevel = &v
	return s
}

func (s *ListAuditRiskRulesRequest) SetWarnLevelName(v string) *ListAuditRiskRulesRequest {
	s.WarnLevelName = &v
	return s
}

func (s *ListAuditRiskRulesRequest) Validate() error {
	return dara.Validate(s)
}
