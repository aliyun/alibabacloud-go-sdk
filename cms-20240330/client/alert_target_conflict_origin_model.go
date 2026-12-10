// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictOrigin interface {
	dara.Model
	String() string
	GoString() string
	SetGmtModified(v string) *AlertTargetConflictOrigin
	GetGmtModified() *string
	SetIdentifier(v string) *AlertTargetConflictOrigin
	GetIdentifier() *string
	SetName(v string) *AlertTargetConflictOrigin
	GetName() *string
	SetOriginKind(v string) *AlertTargetConflictOrigin
	GetOriginKind() *string
}

type AlertTargetConflictOrigin struct {
	// The modification time in ISO 8601 format, including the time zone. This is not the synchronization completion time and can be empty.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The original business identifier of the origin, which is saved and returned as-is for newly detected objects without masking. The physical row ID is not returned.
	//
	// example:
	//
	// cms-contact-1001
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// The original name of the origin, which is saved and returned as-is for newly detected objects without masking and displayed as plain text.
	//
	// example:
	//
	// On-call contact
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The origin type of the independent or derived object, such as DIRECT_WEBHOOK or CONTACT_CALLBACK.
	//
	// example:
	//
	// CMS_CONTACT
	OriginKind *string `json:"originKind,omitempty" xml:"originKind,omitempty"`
}

func (s AlertTargetConflictOrigin) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictOrigin) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictOrigin) GetGmtModified() *string {
	return s.GmtModified
}

func (s *AlertTargetConflictOrigin) GetIdentifier() *string {
	return s.Identifier
}

func (s *AlertTargetConflictOrigin) GetName() *string {
	return s.Name
}

func (s *AlertTargetConflictOrigin) GetOriginKind() *string {
	return s.OriginKind
}

func (s *AlertTargetConflictOrigin) SetGmtModified(v string) *AlertTargetConflictOrigin {
	s.GmtModified = &v
	return s
}

func (s *AlertTargetConflictOrigin) SetIdentifier(v string) *AlertTargetConflictOrigin {
	s.Identifier = &v
	return s
}

func (s *AlertTargetConflictOrigin) SetName(v string) *AlertTargetConflictOrigin {
	s.Name = &v
	return s
}

func (s *AlertTargetConflictOrigin) SetOriginKind(v string) *AlertTargetConflictOrigin {
	s.OriginKind = &v
	return s
}

func (s *AlertTargetConflictOrigin) Validate() error {
	return dara.Validate(s)
}
