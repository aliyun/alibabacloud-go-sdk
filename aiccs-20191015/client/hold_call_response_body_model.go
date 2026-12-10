// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHoldCallResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *HoldCallResponseBody
	GetCode() *string
	SetMessage(v string) *HoldCallResponseBody
	GetMessage() *string
	SetRequestId(v string) *HoldCallResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *HoldCallResponseBody
	GetSuccess() *bool
}

type HoldCallResponseBody struct {
	// The error code.
	//
	// example:
	//
	// Success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// xxxx
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID used to trace the error cause.
	//
	// example:
	//
	// EE338D98-9BD3-4413-B165
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s HoldCallResponseBody) String() string {
	return dara.Prettify(s)
}

func (s HoldCallResponseBody) GoString() string {
	return s.String()
}

func (s *HoldCallResponseBody) GetCode() *string {
	return s.Code
}

func (s *HoldCallResponseBody) GetMessage() *string {
	return s.Message
}

func (s *HoldCallResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *HoldCallResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *HoldCallResponseBody) SetCode(v string) *HoldCallResponseBody {
	s.Code = &v
	return s
}

func (s *HoldCallResponseBody) SetMessage(v string) *HoldCallResponseBody {
	s.Message = &v
	return s
}

func (s *HoldCallResponseBody) SetRequestId(v string) *HoldCallResponseBody {
	s.RequestId = &v
	return s
}

func (s *HoldCallResponseBody) SetSuccess(v bool) *HoldCallResponseBody {
	s.Success = &v
	return s
}

func (s *HoldCallResponseBody) Validate() error {
	return dara.Validate(s)
}
