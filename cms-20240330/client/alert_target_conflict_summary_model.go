// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictSummary interface {
	dara.Model
	String() string
	GoString() string
	SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictSummary
	GetCandidates() []*AlertTargetConflictCandidate
	SetConflictKinds(v []*string) *AlertTargetConflictSummary
	GetConflictKinds() []*string
	SetConflictSources(v []*string) *AlertTargetConflictSummary
	GetConflictSources() []*string
	SetDifferenceFields(v []*string) *AlertTargetConflictSummary
	GetDifferenceFields() []*string
	SetObjectKey(v string) *AlertTargetConflictSummary
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictSummary
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictSummary
	GetObservedAt() *string
	SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictSummary
	GetPrediction() *AlertTargetConflictPrediction
}

type AlertTargetConflictSummary struct {
	// The complete candidate array saved during detection. Business identifiers and names from new detections are returned as-is without masking. Multiple items from the same source are allowed, and source-to-single-value mapping overrides are not used.
	Candidates []*AlertTargetConflictCandidate `json:"candidates,omitempty" xml:"candidates,omitempty" type:"Repeated"`
	// The non-mutually exclusive tags, including inter-source, source-to-target, and same-source candidate differences.
	ConflictKinds []*string `json:"conflictKinds,omitempty" xml:"conflictKinds,omitempty" type:"Repeated"`
	// The CMS, ARMS, and OBS source tags involved in the conflict.
	ConflictSources []*string `json:"conflictSources,omitempty" xml:"conflictSources,omitempty" type:"Repeated"`
	// The difference field names or paths saved during detection. The original text of dynamic keys from new detections is retained without masking.
	DifferenceFields []*string `json:"differenceFields,omitempty" xml:"differenceFields,omitempty" type:"Repeated"`
	// The stable and opaque target identity key, which is not a raw identifier, content hash, or authorization credential.
	//
	// example:
	//
	// opaque-example-contact-key
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// The object type, such as CONTACT, CONTACT_GROUP, ALERT_ROBOT, or WEBHOOK. Schedules are not included.
	//
	// example:
	//
	// CONTACT
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The observation time in ISO 8601 format with time zone, indicating the last complete evaluation time for this identity.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// The prediction saved along with the detection. When disabled, the state is NOT_ENABLED.
	Prediction *AlertTargetConflictPrediction `json:"prediction,omitempty" xml:"prediction,omitempty"`
}

func (s AlertTargetConflictSummary) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictSummary) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictSummary) GetCandidates() []*AlertTargetConflictCandidate {
	return s.Candidates
}

func (s *AlertTargetConflictSummary) GetConflictKinds() []*string {
	return s.ConflictKinds
}

func (s *AlertTargetConflictSummary) GetConflictSources() []*string {
	return s.ConflictSources
}

func (s *AlertTargetConflictSummary) GetDifferenceFields() []*string {
	return s.DifferenceFields
}

func (s *AlertTargetConflictSummary) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictSummary) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictSummary) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictSummary) GetPrediction() *AlertTargetConflictPrediction {
	return s.Prediction
}

func (s *AlertTargetConflictSummary) SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictSummary {
	s.Candidates = v
	return s
}

func (s *AlertTargetConflictSummary) SetConflictKinds(v []*string) *AlertTargetConflictSummary {
	s.ConflictKinds = v
	return s
}

func (s *AlertTargetConflictSummary) SetConflictSources(v []*string) *AlertTargetConflictSummary {
	s.ConflictSources = v
	return s
}

func (s *AlertTargetConflictSummary) SetDifferenceFields(v []*string) *AlertTargetConflictSummary {
	s.DifferenceFields = v
	return s
}

func (s *AlertTargetConflictSummary) SetObjectKey(v string) *AlertTargetConflictSummary {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictSummary) SetObjectType(v string) *AlertTargetConflictSummary {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictSummary) SetObservedAt(v string) *AlertTargetConflictSummary {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictSummary) SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictSummary {
	s.Prediction = v
	return s
}

func (s *AlertTargetConflictSummary) Validate() error {
	if s.Candidates != nil {
		for _, item := range s.Candidates {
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
