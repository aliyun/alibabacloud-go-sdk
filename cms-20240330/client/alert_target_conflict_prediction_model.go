// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictPrediction interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *AlertTargetConflictPrediction
	GetAction() *string
	SetReason(v string) *AlertTargetConflictPrediction
	GetReason() *string
	SetSelectedCandidateRef(v string) *AlertTargetConflictPrediction
	GetSelectedCandidateRef() *string
	SetSelectedSource(v string) *AlertTargetConflictPrediction
	GetSelectedSource() *string
	SetState(v string) *AlertTargetConflictPrediction
	GetState() *string
}

type AlertTargetConflictPrediction struct {
	// CREATE_OBS、UPDATE_OBS、KEEP_OBS 或 REQUIRES_REVIEW；仅在预判可用时返回。
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// 例如 TARGET_ABSENT、CONTENT_EQUAL、SOURCE_NEWER、TYPE_IMMUTABLE、SAME_SOURCE_TIME_AMBIGUOUS；是安全规则码。
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// 选定候选的安全引用，未能选定时为空。
	SelectedCandidateRef *string `json:"selectedCandidateRef,omitempty" xml:"selectedCandidateRef,omitempty"`
	// 仅算法确实可选定完整来源时返回，优先级 CMS 高于 ARMS；未决时不以低优先来源兜底。
	SelectedSource *string `json:"selectedSource,omitempty" xml:"selectedSource,omitempty"`
	// AVAILABLE：可预判；UNAVAILABLE：同源内容或时间等未决，不任选候选；NOT_ENABLED：能力未启用。
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s AlertTargetConflictPrediction) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictPrediction) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictPrediction) GetAction() *string {
	return s.Action
}

func (s *AlertTargetConflictPrediction) GetReason() *string {
	return s.Reason
}

func (s *AlertTargetConflictPrediction) GetSelectedCandidateRef() *string {
	return s.SelectedCandidateRef
}

func (s *AlertTargetConflictPrediction) GetSelectedSource() *string {
	return s.SelectedSource
}

func (s *AlertTargetConflictPrediction) GetState() *string {
	return s.State
}

func (s *AlertTargetConflictPrediction) SetAction(v string) *AlertTargetConflictPrediction {
	s.Action = &v
	return s
}

func (s *AlertTargetConflictPrediction) SetReason(v string) *AlertTargetConflictPrediction {
	s.Reason = &v
	return s
}

func (s *AlertTargetConflictPrediction) SetSelectedCandidateRef(v string) *AlertTargetConflictPrediction {
	s.SelectedCandidateRef = &v
	return s
}

func (s *AlertTargetConflictPrediction) SetSelectedSource(v string) *AlertTargetConflictPrediction {
	s.SelectedSource = &v
	return s
}

func (s *AlertTargetConflictPrediction) SetState(v string) *AlertTargetConflictPrediction {
	s.State = &v
	return s
}

func (s *AlertTargetConflictPrediction) Validate() error {
	return dara.Validate(s)
}
