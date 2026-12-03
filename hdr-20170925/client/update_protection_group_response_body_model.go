// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProtectionGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateProtectionGroupResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateProtectionGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateProtectionGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateProtectionGroupResponseBody
	GetSuccess() *bool
}

type UpdateProtectionGroupResponseBody struct {
	// The return code. The value is 200 if the call is successful. If the call fails, the value is a numeric string that corresponds to the error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful. If the call fails, the value is the error description.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. The ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateProtectionGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateProtectionGroupResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateProtectionGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateProtectionGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateProtectionGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateProtectionGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateProtectionGroupResponseBody) SetCode(v string) *UpdateProtectionGroupResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateProtectionGroupResponseBody) SetMessage(v string) *UpdateProtectionGroupResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateProtectionGroupResponseBody) SetRequestId(v string) *UpdateProtectionGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateProtectionGroupResponseBody) SetSuccess(v bool) *UpdateProtectionGroupResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateProtectionGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
