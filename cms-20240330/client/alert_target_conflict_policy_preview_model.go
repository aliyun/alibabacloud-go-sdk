// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictPolicyPreview interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *AlertTargetConflictPolicyPreview
	GetAction() *string
	SetDesiredCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview
	GetDesiredCandidateRefs() []*string
	SetDesiredSource(v string) *AlertTargetConflictPolicyPreview
	GetDesiredSource() *string
	SetFallbackPolicy(v string) *AlertTargetConflictPolicyPreview
	GetFallbackPolicy() *string
	SetFallbackUsed(v bool) *AlertTargetConflictPolicyPreview
	GetFallbackUsed() *bool
	SetObjectKey(v string) *AlertTargetConflictPolicyPreview
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictPolicyPreview
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictPolicyPreview
	GetObservedAt() *string
	SetPreferredSource(v string) *AlertTargetConflictPolicyPreview
	GetPreferredSource() *string
	SetQualityWarning(v string) *AlertTargetConflictPolicyPreview
	GetQualityWarning() *string
	SetReason(v string) *AlertTargetConflictPolicyPreview
	GetReason() *string
	SetRetainedCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview
	GetRetainedCandidateRefs() []*string
	SetRetainedSource(v string) *AlertTargetConflictPolicyPreview
	GetRetainedSource() *string
	SetState(v string) *AlertTargetConflictPolicyPreview
	GetState() *string
}

type AlertTargetConflictPolicyPreview struct {
	// The expected action. Valid values: CREATE_OBS, UPDATE_OBS, KEEP_OBS, and REQUIRES_REVIEW. The value is null when the action cannot be determined. An approved branch with an unmodifiable type is KEEP_OBS, accompanied by a TYPE_IMMUTABLE_KEEP_OBS warning.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// UPDATE_OBS
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The desired policy candidate references. This is an array of actual strings that completely retains the equivalent candidate references of the desired configuration, bound to the same object in the current version. The value can be null when it cannot be determined. It is not stringified or replaced with actual retained references.
	//
	// if can be null:
	// true
	DesiredCandidateRefs []*string `json:"desiredCandidateRefs,omitempty" xml:"desiredCandidateRefs,omitempty" type:"Repeated"`
	// The desired configuration source that can be determined, such as CMS, ARMS, or OBS. This is used to distinguish from the actual result where content equivalence prevents writing or type constraints retain OBS. The value is null when it is not determined.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// OBS
	DesiredSource *string `json:"desiredSource,omitempty" xml:"desiredSource,omitempty"`
	// The fallback policy. The value is KEEP_LATEST when the fallback is used. The value is null when no fallback is used. Default values are not added to mask pending states.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// KEEP_LATEST
	FallbackPolicy *string `json:"fallbackPolicy,omitempty" xml:"fallbackPolicy,omitempty"`
	// Specifies whether the fallback for a missing preferred source is used. This is a Boolean value. The value is true only when the complete input confirms that the preferred source is missing. If the preferred source exists but is contradictory, fails to parse, or is unwritable, it is not treated as a missing fallback.
	//
	// example:
	//
	// false
	FallbackUsed *bool `json:"fallbackUsed,omitempty" xml:"fallbackUsed,omitempty"`
	// The opaque target identity key in the current result, which is associated with the object from the original List or Get operation. It is not a bare identifier, physical row ID, or authorization credential.
	//
	// example:
	//
	// opaque-example-contact-key
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// The object type, such as CONTACT, CONTACT_GROUP, ALERT_ROBOT, or WEBHOOK. Schedules are not included. The same identifier with different types or custom types are treated as independent identities.
	//
	// example:
	//
	// CONTACT
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The observation time in ISO 8601 format, including the time zone. This is the last complete evaluation time for this identity. Switching policies does not update this time.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// The preferred policy source, which corresponds to CMS, ARMS, or OBS. The value is null when KEEP_LATEST has no single preference or cannot be determined. The CMS source enumeration is not changed to CMS1.0.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// CMS
	PreferredSource *string `json:"preferredSource,omitempty" xml:"preferredSource,omitempty"`
	// The configuration quality warning. This is the security warning code, such as CONFIG_QUALITY or TYPE_IMMUTABLE_KEEP_OBS. The value is null when there is no warning. A determinable retention policy does not imply that quality issues are resolved.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// The OBS candidate lacks a name, which may affect O&M identification after retention
	QualityWarning *string `json:"qualityWarning,omitempty" xml:"qualityWarning,omitempty"`
	// The preview reason. This is the security decision code saved by the backend, such as PREFERRED_SOURCE_PRESENT, PREFERRED_SOURCE_ABSENT, CONTENT_EQUAL, DIRECT_ROBOT_PREFERRED, SAME_SOURCE_DIFFERENCE, SAME_SOURCE_TIME_AMBIGUOUS, or RESULT_REDETECTION_REQUIRED. The replication policy algorithm is not executed on the page.
	//
	// example:
	//
	// The Webhook URLs of the CMS and OBS candidates are inconsistent. CMS is retained according to the policy
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The expected retained candidate references. This is an array of actual strings that retains all equivalent origins. The references must belong to the same object candidate set in the current result. The value can be null when it cannot be determined. An empty array does not indicate successful deletion and is not converted to a JSON string.
	//
	// if can be null:
	// true
	RetainedCandidateRefs []*string `json:"retainedCandidateRefs,omitempty" xml:"retainedCandidateRefs,omitempty" type:"Repeated"`
	// The expected actual retained configuration source, such as CMS, ARMS, or OBS. KEEP_OBS points to the OBS that is actually kept without being written. This indicates the configuration source rather than the physical authoritative table. The value is null when it cannot be determined.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// CMS
	RetainedSource *string `json:"retainedSource,omitempty" xml:"retainedSource,omitempty"`
	// The preview state. Valid values: AVAILABLE: The decision can be accurately expressed. UNAVAILABLE: The basis is missing or the candidate is pending, and the first one is not arbitrarily selected. NOT_ENABLED: The capability is not enabled. AVAILABLE does not imply that the entire account is migrated or that VERIFY has passed.
	//
	// example:
	//
	// AVAILABLE
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s AlertTargetConflictPolicyPreview) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictPolicyPreview) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictPolicyPreview) GetAction() *string {
	return s.Action
}

func (s *AlertTargetConflictPolicyPreview) GetDesiredCandidateRefs() []*string {
	return s.DesiredCandidateRefs
}

func (s *AlertTargetConflictPolicyPreview) GetDesiredSource() *string {
	return s.DesiredSource
}

func (s *AlertTargetConflictPolicyPreview) GetFallbackPolicy() *string {
	return s.FallbackPolicy
}

func (s *AlertTargetConflictPolicyPreview) GetFallbackUsed() *bool {
	return s.FallbackUsed
}

func (s *AlertTargetConflictPolicyPreview) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictPolicyPreview) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictPolicyPreview) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictPolicyPreview) GetPreferredSource() *string {
	return s.PreferredSource
}

func (s *AlertTargetConflictPolicyPreview) GetQualityWarning() *string {
	return s.QualityWarning
}

func (s *AlertTargetConflictPolicyPreview) GetReason() *string {
	return s.Reason
}

func (s *AlertTargetConflictPolicyPreview) GetRetainedCandidateRefs() []*string {
	return s.RetainedCandidateRefs
}

func (s *AlertTargetConflictPolicyPreview) GetRetainedSource() *string {
	return s.RetainedSource
}

func (s *AlertTargetConflictPolicyPreview) GetState() *string {
	return s.State
}

func (s *AlertTargetConflictPolicyPreview) SetAction(v string) *AlertTargetConflictPolicyPreview {
	s.Action = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetDesiredCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview {
	s.DesiredCandidateRefs = v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetDesiredSource(v string) *AlertTargetConflictPolicyPreview {
	s.DesiredSource = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetFallbackPolicy(v string) *AlertTargetConflictPolicyPreview {
	s.FallbackPolicy = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetFallbackUsed(v bool) *AlertTargetConflictPolicyPreview {
	s.FallbackUsed = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetObjectKey(v string) *AlertTargetConflictPolicyPreview {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetObjectType(v string) *AlertTargetConflictPolicyPreview {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetObservedAt(v string) *AlertTargetConflictPolicyPreview {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetPreferredSource(v string) *AlertTargetConflictPolicyPreview {
	s.PreferredSource = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetQualityWarning(v string) *AlertTargetConflictPolicyPreview {
	s.QualityWarning = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetReason(v string) *AlertTargetConflictPolicyPreview {
	s.Reason = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetRetainedCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview {
	s.RetainedCandidateRefs = v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetRetainedSource(v string) *AlertTargetConflictPolicyPreview {
	s.RetainedSource = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetState(v string) *AlertTargetConflictPolicyPreview {
	s.State = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) Validate() error {
	return dara.Validate(s)
}
