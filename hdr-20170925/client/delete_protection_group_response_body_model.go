// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteProtectionGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteProtectionGroupResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteProtectionGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteProtectionGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteProtectionGroupResponseBody
	GetSuccess() *bool
}

type DeleteProtectionGroupResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string corresponding to the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful, or the error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteProtectionGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteProtectionGroupResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteProtectionGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteProtectionGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteProtectionGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteProtectionGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteProtectionGroupResponseBody) SetCode(v string) *DeleteProtectionGroupResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteProtectionGroupResponseBody) SetMessage(v string) *DeleteProtectionGroupResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteProtectionGroupResponseBody) SetRequestId(v string) *DeleteProtectionGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteProtectionGroupResponseBody) SetSuccess(v bool) *DeleteProtectionGroupResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteProtectionGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
