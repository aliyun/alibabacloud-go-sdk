// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iManageAgentEntitlementsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEdition(v string) *ManageAgentEntitlementsResponseBody
	GetEdition() *string
	SetEffective(v bool) *ManageAgentEntitlementsResponseBody
	GetEffective() *bool
	SetError(v *ManageAgentEntitlementsResponseBodyError) *ManageAgentEntitlementsResponseBody
	GetError() *ManageAgentEntitlementsResponseBodyError
	SetStatus(v string) *ManageAgentEntitlementsResponseBody
	GetStatus() *string
}

type ManageAgentEntitlementsResponseBody struct {
	// The current entitlement edition. A value of `NONE` indicates that there is no current edition.
	//
	// This parameter is required.
	//
	// example:
	//
	// BASIC
	Edition *string `json:"edition,omitempty" xml:"edition,omitempty"`
	// Indicates whether the current entitlement is available.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Effective *bool `json:"effective,omitempty" xml:"effective,omitempty"`
	// The error details returned when the request fails, including the error code, message, and request correlation ID.
	Error *ManageAgentEntitlementsResponseBodyError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The current entitlement status.
	//
	// This parameter is required.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ManageAgentEntitlementsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ManageAgentEntitlementsResponseBody) GoString() string {
	return s.String()
}

func (s *ManageAgentEntitlementsResponseBody) GetEdition() *string {
	return s.Edition
}

func (s *ManageAgentEntitlementsResponseBody) GetEffective() *bool {
	return s.Effective
}

func (s *ManageAgentEntitlementsResponseBody) GetError() *ManageAgentEntitlementsResponseBodyError {
	return s.Error
}

func (s *ManageAgentEntitlementsResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ManageAgentEntitlementsResponseBody) SetEdition(v string) *ManageAgentEntitlementsResponseBody {
	s.Edition = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) SetEffective(v bool) *ManageAgentEntitlementsResponseBody {
	s.Effective = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) SetError(v *ManageAgentEntitlementsResponseBodyError) *ManageAgentEntitlementsResponseBody {
	s.Error = v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) SetStatus(v string) *ManageAgentEntitlementsResponseBody {
	s.Status = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ManageAgentEntitlementsResponseBodyError struct {
	// The error code that can be identified by programs.
	//
	// This parameter is required.
	//
	// example:
	//
	// INVALID_REQUEST
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The human-readable error message.
	//
	// This parameter is required.
	//
	// example:
	//
	// invalid request
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request correlation ID used for troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// entitlement-query-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ManageAgentEntitlementsResponseBodyError) String() string {
	return dara.Prettify(s)
}

func (s ManageAgentEntitlementsResponseBodyError) GoString() string {
	return s.String()
}

func (s *ManageAgentEntitlementsResponseBodyError) GetCode() *string {
	return s.Code
}

func (s *ManageAgentEntitlementsResponseBodyError) GetMessage() *string {
	return s.Message
}

func (s *ManageAgentEntitlementsResponseBodyError) GetRequestId() *string {
	return s.RequestId
}

func (s *ManageAgentEntitlementsResponseBodyError) SetCode(v string) *ManageAgentEntitlementsResponseBodyError {
	s.Code = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBodyError) SetMessage(v string) *ManageAgentEntitlementsResponseBodyError {
	s.Message = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBodyError) SetRequestId(v string) *ManageAgentEntitlementsResponseBodyError {
	s.RequestId = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBodyError) Validate() error {
	return dara.Validate(s)
}
