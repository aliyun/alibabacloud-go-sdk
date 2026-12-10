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
	// The predicted action. Valid values: CREATE_OBS, UPDATE_OBS, KEEP_OBS, and REQUIRES_REVIEW. This parameter is returned only when the prediction is available.
	//
	// example:
	//
	// UPDATE_OBS
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The predicted reason, such as TARGET_ABSENT, CONTENT_EQUAL, SOURCE_NEWER, TYPE_IMMUTABLE, or SAME_SOURCE_TIME_AMBIGUOUS. This is a security rule code.
	//
	// example:
	//
	// The preferred source CMS for the policy has available candidates
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The security reference of the selected candidate. This parameter is empty when no candidate is selected.
	//
	// example:
	//
	// opaque-cms-1
	SelectedCandidateRef *string `json:"selectedCandidateRef,omitempty" xml:"selectedCandidateRef,omitempty"`
	// The selected source. This parameter is returned only when the algorithm can definitively select a complete source. The priority of CMS is higher than that of ARMS. A lower-priority source is not used as a fallback when the selection is unresolved.
	//
	// example:
	//
	// CMS
	SelectedSource *string `json:"selectedSource,omitempty" xml:"selectedSource,omitempty"`
	// The prediction state. Valid values:
	//
	// - AVAILABLE: Predictable.
	//
	// - UNAVAILABLE: Unresolved due to identical source content or sequence order, and no candidate is selected.
	//
	// - NOT_ENABLED: The capability is not enabled.
	//
	// example:
	//
	// AVAILABLE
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
