// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictFieldValue interface {
	dara.Model
	String() string
	GoString() string
	SetCandidateRef(v string) *AlertTargetConflictFieldValue
	GetCandidateRef() *string
	SetDisplayValue(v interface{}) *AlertTargetConflictFieldValue
	GetDisplayValue() interface{}
	SetDisplayValueJson(v string) *AlertTargetConflictFieldValue
	GetDisplayValueJson() *string
	SetMasked(v bool) *AlertTargetConflictFieldValue
	GetMasked() *bool
	SetPresent(v bool) *AlertTargetConflictFieldValue
	GetPresent() *bool
}

type AlertTargetConflictFieldValue struct {
	// 该值所属候选的 CandidateRef。
	CandidateRef *string `json:"candidateRef,omitempty" xml:"candidateRef,omitempty"`
	// 兼容原值字段，按检测时类型返回；POP 出参映射可能省略 null 键。新检测优先使用 displayValueJson 恢复精确原值，不能从省略键推定 null 或空集合。旧结果可能仍为已脱敏值，需重新检测。
	//
	// if can be null:
	// true
	DisplayValue interface{} `json:"displayValue,omitempty" xml:"displayValue,omitempty"`
	// 可选的原值承载字段，仅 present=true、masked=false 且原路径可精确回查的新检测值提供。内容是一个完整 JSON 值的序列化字符串：null 为字符串 null，空串为两个引号，数组和对象保持结构，数字保持精度。解码后是候选原值，不是显示文案；不得用普通浮点解析损坏高精度数值。旧结果、不可回查的子路径和派生比较视图不提供，必要时使用已保存完整根字段；字段缺失不能补空值。此字段不改变 different、字段存在性或策略结论。
	DisplayValueJson *string `json:"displayValueJson,omitempty" xml:"displayValueJson,omitempty"`
	// 历史兼容字段；新代码生成的检测结果不脱敏，固定为 false。旧结果可能为 true，需新代码部署后重新检测才能生成未脱敏结果；true 不表示字段缺失。
	Masked *bool `json:"masked,omitempty" xml:"masked,omitempty"`
	// false 表示字段不存在；true 表示字段存在，包括值为 null；遮罩状态由 masked 表示。
	Present *bool `json:"present,omitempty" xml:"present,omitempty"`
}

func (s AlertTargetConflictFieldValue) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictFieldValue) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictFieldValue) GetCandidateRef() *string {
	return s.CandidateRef
}

func (s *AlertTargetConflictFieldValue) GetDisplayValue() interface{} {
	return s.DisplayValue
}

func (s *AlertTargetConflictFieldValue) GetDisplayValueJson() *string {
	return s.DisplayValueJson
}

func (s *AlertTargetConflictFieldValue) GetMasked() *bool {
	return s.Masked
}

func (s *AlertTargetConflictFieldValue) GetPresent() *bool {
	return s.Present
}

func (s *AlertTargetConflictFieldValue) SetCandidateRef(v string) *AlertTargetConflictFieldValue {
	s.CandidateRef = &v
	return s
}

func (s *AlertTargetConflictFieldValue) SetDisplayValue(v interface{}) *AlertTargetConflictFieldValue {
	s.DisplayValue = v
	return s
}

func (s *AlertTargetConflictFieldValue) SetDisplayValueJson(v string) *AlertTargetConflictFieldValue {
	s.DisplayValueJson = &v
	return s
}

func (s *AlertTargetConflictFieldValue) SetMasked(v bool) *AlertTargetConflictFieldValue {
	s.Masked = &v
	return s
}

func (s *AlertTargetConflictFieldValue) SetPresent(v bool) *AlertTargetConflictFieldValue {
	s.Present = &v
	return s
}

func (s *AlertTargetConflictFieldValue) Validate() error {
	return dara.Validate(s)
}
