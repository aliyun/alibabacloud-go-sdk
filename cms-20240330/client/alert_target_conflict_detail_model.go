// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictDetail interface {
	dara.Model
	String() string
	GoString() string
	SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictDetail
	GetCandidates() []*AlertTargetConflictCandidate
	SetConflictKinds(v []*string) *AlertTargetConflictDetail
	GetConflictKinds() []*string
	SetConflictSources(v []*string) *AlertTargetConflictDetail
	GetConflictSources() []*string
	SetDifferenceFields(v []*string) *AlertTargetConflictDetail
	GetDifferenceFields() []*string
	SetFieldRows(v []*AlertTargetConflictFieldRow) *AlertTargetConflictDetail
	GetFieldRows() []*AlertTargetConflictFieldRow
	SetObjectKey(v string) *AlertTargetConflictDetail
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictDetail
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictDetail
	GetObservedAt() *string
	SetPairs(v []*AlertTargetConflictPair) *AlertTargetConflictDetail
	GetPairs() []*AlertTargetConflictPair
	SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictDetail
	GetPrediction() *AlertTargetConflictPrediction
	SetView(v string) *AlertTargetConflictDetail
	GetView() *string
}

type AlertTargetConflictDetail struct {
	// The candidates saved during detection. Business identifiers and names from new detections are returned as-is without masking, preserving multi-values and origins from the same source.
	Candidates []*AlertTargetConflictCandidate `json:"candidates,omitempty" xml:"candidates,omitempty" type:"Repeated"`
	// The non-mutually exclusive labels for differences between sources, between source and target, and among candidates from the same source.
	ConflictKinds []*string `json:"conflictKinds,omitempty" xml:"conflictKinds,omitempty" type:"Repeated"`
	// The source labels for CMS, ARMS, and OBS involved in the conflict.
	ConflictSources []*string `json:"conflictSources,omitempty" xml:"conflictSources,omitempty" type:"Repeated"`
	// The difference field names or paths saved during detection. The original text of dynamic keys in new detections is preserved without masking.
	DifferenceFields []*string `json:"differenceFields,omitempty" xml:"differenceFields,omitempty" type:"Repeated"`
	// The field rows for this details page. Field values and paths in new detections are not masked, preserving original values and types. The page size and cursor are located at the top level of the response as MaxResults and NextToken. TotalCount is the total number of field rows for the selected comparison pair and view.
	FieldRows []*AlertTargetConflictFieldRow `json:"fieldRows,omitempty" xml:"fieldRows,omitempty" type:"Repeated"`
	// The stable and opaque target identity key in the current successful result.
	//
	// example:
	//
	// opaque-example-contact-key
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// The object type. Valid values: CONTACT, CONTACT_GROUP, ALERT_ROBOT, and WEBHOOK.
	//
	// example:
	//
	// CONTACT
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The last complete observation time for this identity in ISO 8601 format with time zone. This is not the current configuration time.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// The saved comparison pairs selected by Pair or left and right CandidateRef. References from other objects or versions cannot be selected.
	Pairs []*AlertTargetConflictPair `json:"pairs,omitempty" xml:"pairs,omitempty" type:"Repeated"`
	// The prediction saved during the detection phase. It is not recalculated during details queries.
	Prediction *AlertTargetConflictPrediction `json:"prediction,omitempty" xml:"prediction,omitempty"`
	// The field view. Valid values: DIFFERENCES for difference fields only, and COMPARED_FIELDS for all compared whitelist fields. Business values in these fields are not masked in new detections. The RAW view is not added or supported.
	//
	// example:
	//
	// DIFFERENCES
	View *string `json:"view,omitempty" xml:"view,omitempty"`
}

func (s AlertTargetConflictDetail) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictDetail) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictDetail) GetCandidates() []*AlertTargetConflictCandidate {
	return s.Candidates
}

func (s *AlertTargetConflictDetail) GetConflictKinds() []*string {
	return s.ConflictKinds
}

func (s *AlertTargetConflictDetail) GetConflictSources() []*string {
	return s.ConflictSources
}

func (s *AlertTargetConflictDetail) GetDifferenceFields() []*string {
	return s.DifferenceFields
}

func (s *AlertTargetConflictDetail) GetFieldRows() []*AlertTargetConflictFieldRow {
	return s.FieldRows
}

func (s *AlertTargetConflictDetail) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictDetail) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictDetail) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictDetail) GetPairs() []*AlertTargetConflictPair {
	return s.Pairs
}

func (s *AlertTargetConflictDetail) GetPrediction() *AlertTargetConflictPrediction {
	return s.Prediction
}

func (s *AlertTargetConflictDetail) GetView() *string {
	return s.View
}

func (s *AlertTargetConflictDetail) SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictDetail {
	s.Candidates = v
	return s
}

func (s *AlertTargetConflictDetail) SetConflictKinds(v []*string) *AlertTargetConflictDetail {
	s.ConflictKinds = v
	return s
}

func (s *AlertTargetConflictDetail) SetConflictSources(v []*string) *AlertTargetConflictDetail {
	s.ConflictSources = v
	return s
}

func (s *AlertTargetConflictDetail) SetDifferenceFields(v []*string) *AlertTargetConflictDetail {
	s.DifferenceFields = v
	return s
}

func (s *AlertTargetConflictDetail) SetFieldRows(v []*AlertTargetConflictFieldRow) *AlertTargetConflictDetail {
	s.FieldRows = v
	return s
}

func (s *AlertTargetConflictDetail) SetObjectKey(v string) *AlertTargetConflictDetail {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictDetail) SetObjectType(v string) *AlertTargetConflictDetail {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictDetail) SetObservedAt(v string) *AlertTargetConflictDetail {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictDetail) SetPairs(v []*AlertTargetConflictPair) *AlertTargetConflictDetail {
	s.Pairs = v
	return s
}

func (s *AlertTargetConflictDetail) SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictDetail {
	s.Prediction = v
	return s
}

func (s *AlertTargetConflictDetail) SetView(v string) *AlertTargetConflictDetail {
	s.View = &v
	return s
}

func (s *AlertTargetConflictDetail) Validate() error {
	if s.Candidates != nil {
		for _, item := range s.Candidates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.FieldRows != nil {
		for _, item := range s.FieldRows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Pairs != nil {
		for _, item := range s.Pairs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Prediction != nil {
		if err := s.Prediction.Validate(); err != nil {
			return err
		}
	}
	return nil
}
