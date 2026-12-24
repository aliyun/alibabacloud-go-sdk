// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictPair interface {
	dara.Model
	String() string
	GoString() string
	SetConflictKind(v string) *AlertTargetConflictPair
	GetConflictKind() *string
	SetDifferenceFields(v []*string) *AlertTargetConflictPair
	GetDifferenceFields() []*string
	SetLeftCandidateRef(v string) *AlertTargetConflictPair
	GetLeftCandidateRef() *string
	SetPair(v string) *AlertTargetConflictPair
	GetPair() *string
	SetRightCandidateRef(v string) *AlertTargetConflictPair
	GetRightCandidateRef() *string
}

type AlertTargetConflictPair struct {
	// SOURCE_SOURCE_DIFFERENCE：来源之间不同；SOURCE_TARGET_DIFFERENCE：来源与 OBS 不同；SAME_SOURCE_DIFFERENCE：同源候选不同。
	ConflictKind *string `json:"conflictKind,omitempty" xml:"conflictKind,omitempty"`
	// 检测时保存的差异字段名或路径；新检测保留动态键原文，不脱敏。
	DifferenceFields []*string `json:"differenceFields,omitempty" xml:"differenceFields,omitempty" type:"Repeated"`
	// 对应 Candidates 数组中的 CandidateRef。
	LeftCandidateRef *string `json:"leftCandidateRef,omitempty" xml:"leftCandidateRef,omitempty"`
	// 保存的比较对不透明标识，可作为详情请求 Pair；仅在本结果版本和 ObjectKey 内有效。
	Pair *string `json:"pair,omitempty" xml:"pair,omitempty"`
	// 对应 Candidates 数组中的 CandidateRef。
	RightCandidateRef *string `json:"rightCandidateRef,omitempty" xml:"rightCandidateRef,omitempty"`
}

func (s AlertTargetConflictPair) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictPair) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictPair) GetConflictKind() *string {
	return s.ConflictKind
}

func (s *AlertTargetConflictPair) GetDifferenceFields() []*string {
	return s.DifferenceFields
}

func (s *AlertTargetConflictPair) GetLeftCandidateRef() *string {
	return s.LeftCandidateRef
}

func (s *AlertTargetConflictPair) GetPair() *string {
	return s.Pair
}

func (s *AlertTargetConflictPair) GetRightCandidateRef() *string {
	return s.RightCandidateRef
}

func (s *AlertTargetConflictPair) SetConflictKind(v string) *AlertTargetConflictPair {
	s.ConflictKind = &v
	return s
}

func (s *AlertTargetConflictPair) SetDifferenceFields(v []*string) *AlertTargetConflictPair {
	s.DifferenceFields = v
	return s
}

func (s *AlertTargetConflictPair) SetLeftCandidateRef(v string) *AlertTargetConflictPair {
	s.LeftCandidateRef = &v
	return s
}

func (s *AlertTargetConflictPair) SetPair(v string) *AlertTargetConflictPair {
	s.Pair = &v
	return s
}

func (s *AlertTargetConflictPair) SetRightCandidateRef(v string) *AlertTargetConflictPair {
	s.RightCandidateRef = &v
	return s
}

func (s *AlertTargetConflictPair) Validate() error {
	return dara.Validate(s)
}
