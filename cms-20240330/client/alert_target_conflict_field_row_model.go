// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictFieldRow interface {
	dara.Model
	String() string
	GoString() string
	SetDifferent(v bool) *AlertTargetConflictFieldRow
	GetDifferent() *bool
	SetFieldRef(v string) *AlertTargetConflictFieldRow
	GetFieldRef() *string
	SetLabel(v string) *AlertTargetConflictFieldRow
	GetLabel() *string
	SetLeft(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow
	GetLeft() *AlertTargetConflictFieldValue
	SetPathSegments(v []*string) *AlertTargetConflictFieldRow
	GetPathSegments() []*string
	SetRight(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow
	GetRight() *AlertTargetConflictFieldValue
}

type AlertTargetConflictFieldRow struct {
	// Indicates whether the actual content differs based on the comparison at the time of detection. For legacy results, this field may still be true even if the masked values on both sides are identical.
	//
	// example:
	//
	// true
	Different *bool `json:"different,omitempty" xml:"different,omitempty"`
	// The opaque reference used to locate the saved field row. It is separate from the original field path text in pathSegments and is not a business value.
	//
	// example:
	//
	// config.url
	FieldRef *string `json:"fieldRef,omitempty" xml:"fieldRef,omitempty"`
	// The field label saved during detection. New detections are not masked and are used for plain text rendering.
	//
	// example:
	//
	// Webhook URL
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The saved existence, display value, and legacy-compatible masking flag of the left candidate field. New detections retain the original value and type, and the masked flag is fixed to false.
	Left *AlertTargetConflictFieldValue `json:"left,omitempty" xml:"left,omitempty"`
	// The field path segments saved during detection, which include static field names and original dynamic keys. New detections are not masked or replaced with secure aliases.
	PathSegments []*string `json:"pathSegments,omitempty" xml:"pathSegments,omitempty" type:"Repeated"`
	// The saved existence, display value, and legacy-compatible masking flag of the right candidate field. New detections retain the original value and type, and the masked flag is fixed to false.
	Right *AlertTargetConflictFieldValue `json:"right,omitempty" xml:"right,omitempty"`
}

func (s AlertTargetConflictFieldRow) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictFieldRow) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictFieldRow) GetDifferent() *bool {
	return s.Different
}

func (s *AlertTargetConflictFieldRow) GetFieldRef() *string {
	return s.FieldRef
}

func (s *AlertTargetConflictFieldRow) GetLabel() *string {
	return s.Label
}

func (s *AlertTargetConflictFieldRow) GetLeft() *AlertTargetConflictFieldValue {
	return s.Left
}

func (s *AlertTargetConflictFieldRow) GetPathSegments() []*string {
	return s.PathSegments
}

func (s *AlertTargetConflictFieldRow) GetRight() *AlertTargetConflictFieldValue {
	return s.Right
}

func (s *AlertTargetConflictFieldRow) SetDifferent(v bool) *AlertTargetConflictFieldRow {
	s.Different = &v
	return s
}

func (s *AlertTargetConflictFieldRow) SetFieldRef(v string) *AlertTargetConflictFieldRow {
	s.FieldRef = &v
	return s
}

func (s *AlertTargetConflictFieldRow) SetLabel(v string) *AlertTargetConflictFieldRow {
	s.Label = &v
	return s
}

func (s *AlertTargetConflictFieldRow) SetLeft(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow {
	s.Left = v
	return s
}

func (s *AlertTargetConflictFieldRow) SetPathSegments(v []*string) *AlertTargetConflictFieldRow {
	s.PathSegments = v
	return s
}

func (s *AlertTargetConflictFieldRow) SetRight(v *AlertTargetConflictFieldValue) *AlertTargetConflictFieldRow {
	s.Right = v
	return s
}

func (s *AlertTargetConflictFieldRow) Validate() error {
	if s.Left != nil {
		if err := s.Left.Validate(); err != nil {
			return err
		}
	}
	if s.Right != nil {
		if err := s.Right.Validate(); err != nil {
			return err
		}
	}
	return nil
}
