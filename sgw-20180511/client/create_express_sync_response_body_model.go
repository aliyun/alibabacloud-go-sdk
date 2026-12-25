// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateExpressSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateExpressSyncResponseBody
	GetCode() *string
	SetExpressSyncId(v string) *CreateExpressSyncResponseBody
	GetExpressSyncId() *string
	SetMessage(v string) *CreateExpressSyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateExpressSyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateExpressSyncResponseBody
	GetSuccess() *bool
}

type CreateExpressSyncResponseBody struct {
	// The HTTP status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The ID of the express synchronization group.
	//
	// example:
	//
	// sync-0001xv7je357xn8tr***
	ExpressSyncId *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EEFC9927-B097-446D-8FDA-F848C8B2C9E0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateExpressSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateExpressSyncResponseBody) GoString() string {
	return s.String()
}

func (s *CreateExpressSyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateExpressSyncResponseBody) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *CreateExpressSyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateExpressSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateExpressSyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateExpressSyncResponseBody) SetCode(v string) *CreateExpressSyncResponseBody {
	s.Code = &v
	return s
}

func (s *CreateExpressSyncResponseBody) SetExpressSyncId(v string) *CreateExpressSyncResponseBody {
	s.ExpressSyncId = &v
	return s
}

func (s *CreateExpressSyncResponseBody) SetMessage(v string) *CreateExpressSyncResponseBody {
	s.Message = &v
	return s
}

func (s *CreateExpressSyncResponseBody) SetRequestId(v string) *CreateExpressSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateExpressSyncResponseBody) SetSuccess(v bool) *CreateExpressSyncResponseBody {
	s.Success = &v
	return s
}

func (s *CreateExpressSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
