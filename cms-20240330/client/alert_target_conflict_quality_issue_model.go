// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictQualityIssue interface {
	dara.Model
	String() string
	GoString() string
	SetCandidateRef(v string) *AlertTargetConflictQualityIssue
	GetCandidateRef() *string
	SetFieldRef(v string) *AlertTargetConflictQualityIssue
	GetFieldRef() *string
	SetIdentifier(v string) *AlertTargetConflictQualityIssue
	GetIdentifier() *string
	SetIssueCode(v string) *AlertTargetConflictQualityIssue
	GetIssueCode() *string
	SetIssueKey(v string) *AlertTargetConflictQualityIssue
	GetIssueKey() *string
	SetMessage(v string) *AlertTargetConflictQualityIssue
	GetMessage() *string
	SetName(v string) *AlertTargetConflictQualityIssue
	GetName() *string
	SetObjectKey(v string) *AlertTargetConflictQualityIssue
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictQualityIssue
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictQualityIssue
	GetObservedAt() *string
	SetOriginKind(v string) *AlertTargetConflictQualityIssue
	GetOriginKind() *string
	SetSource(v string) *AlertTargetConflictQualityIssue
	GetSource() *string
}

type AlertTargetConflictQualityIssue struct {
	// The security candidate reference where the configuration quality issue occurs.
	//
	// example:
	//
	// opaque-obs-1
	CandidateRef *string `json:"candidateRef,omitempty" xml:"candidateRef,omitempty"`
	// The secure opaque reference to the associated field, which can be empty.
	//
	// example:
	//
	// name
	FieldRef *string `json:"fieldRef,omitempty" xml:"fieldRef,omitempty"`
	// The business identifier saved and returned as-is by the new detection without masking.
	//
	// example:
	//
	// obs-contact-2002
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// The security configuration quality rule code, which does not include the original configuration or parsing exceptions.
	//
	// example:
	//
	// MISSING_NAME
	IssueCode *string `json:"issueCode,omitempty" xml:"issueCode,omitempty"`
	// The opaque quality prompt key bound to the current version.
	//
	// example:
	//
	// qi-0001
	IssueKey *string `json:"issueKey,omitempty" xml:"issueKey,omitempty"`
	// The general security description, which does not include URLs, dynamic sensitive keys, credentials, or original configurations.
	//
	// example:
	//
	// The candidate is missing a name, which may affect O&M identification if retained
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The object name saved and returned as-is by the new detection without masking and displayed in plain text.
	//
	// example:
	//
	// oncall-backup
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The opaque key associated with the target identity, which does not prove that this object simultaneously has content conflicts.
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
	// The complete observation time when this prompt is generated, in ISO 8601 format including the time zone.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// The security origin type that distinguishes independent objects from contact derivatives.
	//
	// example:
	//
	// OBS_CONTACT
	OriginKind *string `json:"originKind,omitempty" xml:"originKind,omitempty"`
	// The CMS or ARMS source read in the current round or its derivatives, which does not drive OBS-only quality scans.
	//
	// example:
	//
	// OBS
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s AlertTargetConflictQualityIssue) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictQualityIssue) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictQualityIssue) GetCandidateRef() *string {
	return s.CandidateRef
}

func (s *AlertTargetConflictQualityIssue) GetFieldRef() *string {
	return s.FieldRef
}

func (s *AlertTargetConflictQualityIssue) GetIdentifier() *string {
	return s.Identifier
}

func (s *AlertTargetConflictQualityIssue) GetIssueCode() *string {
	return s.IssueCode
}

func (s *AlertTargetConflictQualityIssue) GetIssueKey() *string {
	return s.IssueKey
}

func (s *AlertTargetConflictQualityIssue) GetMessage() *string {
	return s.Message
}

func (s *AlertTargetConflictQualityIssue) GetName() *string {
	return s.Name
}

func (s *AlertTargetConflictQualityIssue) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictQualityIssue) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictQualityIssue) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictQualityIssue) GetOriginKind() *string {
	return s.OriginKind
}

func (s *AlertTargetConflictQualityIssue) GetSource() *string {
	return s.Source
}

func (s *AlertTargetConflictQualityIssue) SetCandidateRef(v string) *AlertTargetConflictQualityIssue {
	s.CandidateRef = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetFieldRef(v string) *AlertTargetConflictQualityIssue {
	s.FieldRef = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetIdentifier(v string) *AlertTargetConflictQualityIssue {
	s.Identifier = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetIssueCode(v string) *AlertTargetConflictQualityIssue {
	s.IssueCode = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetIssueKey(v string) *AlertTargetConflictQualityIssue {
	s.IssueKey = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetMessage(v string) *AlertTargetConflictQualityIssue {
	s.Message = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetName(v string) *AlertTargetConflictQualityIssue {
	s.Name = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetObjectKey(v string) *AlertTargetConflictQualityIssue {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetObjectType(v string) *AlertTargetConflictQualityIssue {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetObservedAt(v string) *AlertTargetConflictQualityIssue {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetOriginKind(v string) *AlertTargetConflictQualityIssue {
	s.OriginKind = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetSource(v string) *AlertTargetConflictQualityIssue {
	s.Source = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) Validate() error {
	return dara.Validate(s)
}
