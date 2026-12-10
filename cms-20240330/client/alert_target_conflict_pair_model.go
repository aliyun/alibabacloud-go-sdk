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
	// The conflict category. SOURCE_SOURCE_DIFFERENCE indicates differences between sources. SOURCE_TARGET_DIFFERENCE indicates differences between the source and OBS. SAME_SOURCE_DIFFERENCE indicates differences between candidates from the same source.
	//
	// example:
	//
	// SOURCE_SOURCE_DIFFERENCE
	ConflictKind *string `json:"conflictKind,omitempty" xml:"conflictKind,omitempty"`
	// The names or paths of the difference fields saved during detection. New detections retain the original text of dynamic keys without masking.
	DifferenceFields []*string `json:"differenceFields,omitempty" xml:"differenceFields,omitempty" type:"Repeated"`
	// The CandidateRef in the Candidates array.
	//
	// example:
	//
	// opaque-cms-1
	LeftCandidateRef *string `json:"leftCandidateRef,omitempty" xml:"leftCandidateRef,omitempty"`
	// The opaque identifier of the saved comparison pair, which can be used as the Pair parameter in detail requests. It is valid only within the current result version and ObjectKey.
	//
	// example:
	//
	// pair-0001
	Pair *string `json:"pair,omitempty" xml:"pair,omitempty"`
	// The CandidateRef in the Candidates array.
	//
	// example:
	//
	// opaque-obs-1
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
