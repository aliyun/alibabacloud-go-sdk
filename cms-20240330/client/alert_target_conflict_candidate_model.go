// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictCandidate interface {
	dara.Model
	String() string
	GoString() string
	SetCandidateRef(v string) *AlertTargetConflictCandidate
	GetCandidateRef() *string
	SetGmtModified(v string) *AlertTargetConflictCandidate
	GetGmtModified() *string
	SetIdentifier(v string) *AlertTargetConflictCandidate
	GetIdentifier() *string
	SetName(v string) *AlertTargetConflictCandidate
	GetName() *string
	SetObservedAt(v string) *AlertTargetConflictCandidate
	GetObservedAt() *string
	SetOriginKind(v string) *AlertTargetConflictCandidate
	GetOriginKind() *string
	SetOrigins(v []*AlertTargetConflictOrigin) *AlertTargetConflictCandidate
	GetOrigins() []*AlertTargetConflictOrigin
	SetSource(v string) *AlertTargetConflictCandidate
	GetSource() *string
}

type AlertTargetConflictCandidate struct {
	// The opaque reference that binds the current result version and ObjectKey. It is not a long-term business ID or authorization credential.
	//
	// example:
	//
	// BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA
	CandidateRef *string `json:"candidateRef,omitempty" xml:"candidateRef,omitempty"`
	// The replica modification time in ISO 8601 format, including the time zone. It is interpreted based on the actual database time zone and precision, is not the DTS catch-up time, and can be empty.
	//
	// example:
	//
	// 2026-11-17T09:00:02Z
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The original identifier variant of this candidate saved and returned as-is by the new detection. It is not masked and is not used to replace the opaque ObjectKey.
	//
	// example:
	//
	// cms-contact-1001
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// The candidate name saved and returned as-is by the new detection. It is not masked, is displayed as plain text, and does not execute any embedded HTML.
	//
	// example:
	//
	// On-call contact
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The observation time in ISO 8601 format, including the time zone. It indicates the time when this candidate was last fully observed during the current detection.
	//
	// example:
	//
	// 2026-11-17T09:00:02Z
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// The origin type, such as DIRECT_WEBHOOK or CONTACT_CALLBACK. It distinguishes independent objects from contact-derived artifacts.
	//
	// example:
	//
	// DIRECT_CONTACT
	OriginKind *string `json:"originKind,omitempty" xml:"originKind,omitempty"`
	// The origin summary. Equivalent candidates can retain multiple origins. The business identifiers and names of the origins from the new detection are saved and returned as-is without data masking, and physical row IDs are not returned.
	Origins []*AlertTargetConflictOrigin `json:"origins,omitempty" xml:"origins,omitempty" type:"Repeated"`
	// The source of the candidate, such as CMS, ARMS, or OBS. This is result metadata, not a customer input parameter for selecting the detection scope.
	//
	// example:
	//
	// CMS
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s AlertTargetConflictCandidate) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictCandidate) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictCandidate) GetCandidateRef() *string {
	return s.CandidateRef
}

func (s *AlertTargetConflictCandidate) GetGmtModified() *string {
	return s.GmtModified
}

func (s *AlertTargetConflictCandidate) GetIdentifier() *string {
	return s.Identifier
}

func (s *AlertTargetConflictCandidate) GetName() *string {
	return s.Name
}

func (s *AlertTargetConflictCandidate) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictCandidate) GetOriginKind() *string {
	return s.OriginKind
}

func (s *AlertTargetConflictCandidate) GetOrigins() []*AlertTargetConflictOrigin {
	return s.Origins
}

func (s *AlertTargetConflictCandidate) GetSource() *string {
	return s.Source
}

func (s *AlertTargetConflictCandidate) SetCandidateRef(v string) *AlertTargetConflictCandidate {
	s.CandidateRef = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetGmtModified(v string) *AlertTargetConflictCandidate {
	s.GmtModified = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetIdentifier(v string) *AlertTargetConflictCandidate {
	s.Identifier = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetName(v string) *AlertTargetConflictCandidate {
	s.Name = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetObservedAt(v string) *AlertTargetConflictCandidate {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetOriginKind(v string) *AlertTargetConflictCandidate {
	s.OriginKind = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetOrigins(v []*AlertTargetConflictOrigin) *AlertTargetConflictCandidate {
	s.Origins = v
	return s
}

func (s *AlertTargetConflictCandidate) SetSource(v string) *AlertTargetConflictCandidate {
	s.Source = &v
	return s
}

func (s *AlertTargetConflictCandidate) Validate() error {
	if s.Origins != nil {
		for _, item := range s.Origins {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
