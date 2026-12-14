// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictFailure interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AlertTargetConflictFailure
	GetCode() *string
	SetMessage(v string) *AlertTargetConflictFailure
	GetMessage() *string
}

type AlertTargetConflictFailure struct {
	// The security failure code during the detection phase, which is not an API call error code.
	//
	// example:
	//
	// DETECTION_READ_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The general security failure description, which does not contain customer configurations, SQL statements, URLs, or credentials.
	//
	// example:
	//
	// The detection timed out while reading source data. Try again later
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s AlertTargetConflictFailure) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictFailure) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictFailure) GetCode() *string {
	return s.Code
}

func (s *AlertTargetConflictFailure) GetMessage() *string {
	return s.Message
}

func (s *AlertTargetConflictFailure) SetCode(v string) *AlertTargetConflictFailure {
	s.Code = &v
	return s
}

func (s *AlertTargetConflictFailure) SetMessage(v string) *AlertTargetConflictFailure {
	s.Message = &v
	return s
}

func (s *AlertTargetConflictFailure) Validate() error {
	return dara.Validate(s)
}
