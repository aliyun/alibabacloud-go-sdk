// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictFieldRow interface {
	dara.Model
	String() string
	GoString() string
	SetDifferent(v bool) *AlertTargetConflictFieldRow
	GetDifferent() *bool
	SetFieldRef(v string) *AlertTargetConflictFieldRow
	GetFieldRef() *string
	SetLabel(v string) *AlertTargetConflictFieldRow
	GetLabel() *string
	SetLeft(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow
	GetLeft() *AlertTargetConflictFieldValue
	SetPathSegments(v []*string) *AlertTargetConflictFieldRow
	GetPathSegments() []*string
	SetRight(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow
	GetRight() *AlertTargetConflictFieldValue
}

type AlertTargetConflictFieldRow struct {
	// 按检测时的真实内容比较；旧结果即使两侧遮罩值相同，本字段仍可能为 true。
	Different *bool `json:"different,omitempty" xml:"different,omitempty"`
	// 用于定位保存字段行的不透明引用；与 pathSegments 中的字段路径原文分开，不是业务值。
	FieldRef *string `json:"fieldRef,omitempty" xml:"fieldRef,omitempty"`
	// 检测时保存的字段标签；新检测不脱敏，供纯文本渲染。
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// 保存的左侧候选字段存在性、显示值和历史兼容遮罩标志；新检测保留原值及类型，masked 固定为 false。
	Left *AlertTargetConflictFieldValue `json:"left,omitempty" xml:"left,omitempty"`
	// 检测时保存的字段路径段，包含静态字段名与动态键原文；新检测不脱敏，不替换为安全别名。
	PathSegments []*string `json:"pathSegments,omitempty" xml:"pathSegments,omitempty" type:"Repeated"`
	// 保存的右侧候选字段存在性、显示值和历史兼容遮罩标志；新检测保留原值及类型，masked 固定为 false。
	Right *AlertTargetConflictFieldValue `json:"right,omitempty" xml:"right,omitempty"`
}

func (s AlertTargetConflictFieldRow) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictFieldRow) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictFieldRow) GetDifferent() *bool {
	return s.Different
}

func (s *AlertTargetConflictFieldRow) GetFieldRef() *string {
	return s.FieldRef
}

func (s *AlertTargetConflictFieldRow) GetLabel() *string {
	return s.Label
}

func (s *AlertTargetConflictFieldRow) GetLeft() *AlertTargetConflictFieldValue {
	return s.Left
}

func (s *AlertTargetConflictFieldRow) GetPathSegments() []*string {
	return s.PathSegments
}

func (s *AlertTargetConflictFieldRow) GetRight() *AlertTargetConflictFieldValue {
	return s.Right
}

func (s *AlertTargetConflictFieldRow) SetDifferent(v bool) *AlertTargetConflictFieldRow {
	s.Different = &v
	return s
}

func (s *AlertTargetConflictFieldRow) SetFieldRef(v string) *AlertTargetConflictFieldRow {
	s.FieldRef = &v
	return s
}

func (s *AlertTargetConflictFieldRow) SetLabel(v string) *AlertTargetConflictFieldRow {
	s.Label = &v
	return s
}

func (s *AlertTargetConflictFieldRow) SetLeft(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow {
	s.Left = v
	return s
}

func (s *AlertTargetConflictFieldRow) SetPathSegments(v []*string) *AlertTargetConflictFieldRow {
	s.PathSegments = v
	return s
}

func (s *AlertTargetConflictFieldRow) SetRight(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow {
	s.Right = v
	return s
}

func (s *AlertTargetConflictFieldRow) Validate() error {
	if s.Left != nil {
		if err := s.Left.Validate(); err != nil {
			return err
		}
	}
	if s.Right != nil {
		if err := s.Right.Validate(); err != nil {
			return err
		}
	}
	return nil
}
