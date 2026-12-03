// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnregisterServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UnregisterServerResponseBody
	GetCode() *string
	SetMessage(v string) *UnregisterServerResponseBody
	GetMessage() *string
	SetRequestId(v string) *UnregisterServerResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UnregisterServerResponseBody
	GetSuccess() *bool
}

type UnregisterServerResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D2E81EC9-B206-54EA-BBCF-9D4D6AFE7AA8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UnregisterServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnregisterServerResponseBody) GoString() string {
	return s.String()
}

func (s *UnregisterServerResponseBody) GetCode() *string {
	return s.Code
}

func (s *UnregisterServerResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UnregisterServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnregisterServerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UnregisterServerResponseBody) SetCode(v string) *UnregisterServerResponseBody {
	s.Code = &v
	return s
}

func (s *UnregisterServerResponseBody) SetMessage(v string) *UnregisterServerResponseBody {
	s.Message = &v
	return s
}

func (s *UnregisterServerResponseBody) SetRequestId(v string) *UnregisterServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnregisterServerResponseBody) SetSuccess(v bool) *UnregisterServerResponseBody {
	s.Success = &v
	return s
}

func (s *UnregisterServerResponseBody) Validate() error {
	return dara.Validate(s)
}
