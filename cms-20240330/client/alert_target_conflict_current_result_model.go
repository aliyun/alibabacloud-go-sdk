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
	// 当前成功结果按目标身份去重的冲突数；零不等于没有质量提示。
	ConflictCount *int64 `json:"conflictCount,omitempty" xml:"conflictCount,omitempty"`
	// 四类对象分别统计的去重冲突数，不叠加比较对和冲突标签。
	CountsByType *AlertTargetConflictCountsByType `json:"countsByType,omitempty" xml:"countsByType,omitempty"`
	// CURRENT_UNIFIED_DB_AT_DETECTION：检测执行时读取的统一库，不是历史 dry-run 或每次查询的当前配置。
	DataBasis *string `json:"dataBasis,omitempty" xml:"dataBasis,omitempty"`
	// ISO 8601 格式，包含时区；本结果原子发布的时间。
	PublishedAt *string `json:"publishedAt,omitempty" xml:"publishedAt,omitempty"`
	// 独立于内容冲突的配置质量提示总数，可通过 CONFIG_QUALITY 列表分页读取。
	QualityIssueCount *int64 `json:"qualityIssueCount,omitempty" xml:"qualityIssueCount,omitempty"`
	// ISO 8601 格式，包含时区；本轮读取区间的结束，不承诺整户单瞬间快照。
	ReadCompletedAt *string `json:"readCompletedAt,omitempty" xml:"readCompletedAt,omitempty"`
	// ISO 8601 格式，包含时区；本轮读取区间的开始。
	ReadStartedAt *string `json:"readStartedAt,omitempty" xml:"readStartedAt,omitempty"`
	// 最新成功发布的不透明版本，只能匹配当前结果，不能用于历史浏览。
	ResultVersion *string `json:"resultVersion,omitempty" xml:"resultVersion,omitempty"`
	// 生成本次成功结果的固定比较规则版本。
	RuleVersion *string `json:"ruleVersion,omitempty" xml:"ruleVersion,omitempty"`
	// 本期固定范围为 CMS/ARMS 对照 OBS；sourceSystems、objectTypes 是字符串数组，两个范围标记为布尔值，不包含排班。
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
