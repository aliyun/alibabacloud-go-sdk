// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtectionGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateProtectionGroupResponseBody
	GetCode() *string
	SetMessage(v string) *CreateProtectionGroupResponseBody
	GetMessage() *string
	SetProtectionGroupId(v string) *CreateProtectionGroupResponseBody
	GetProtectionGroupId() *string
	SetRequestId(v string) *CreateProtectionGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateProtectionGroupResponseBody
	GetSuccess() *bool
}

type CreateProtectionGroupResponseBody struct {
	// The return code. The value is 200 if the call succeeds. If the call fails, the value is the numeric string of the error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call succeeds. If the call fails, the value is the error description.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the protection group.
	//
	// example:
	//
	// pg-000dr7p9vj91vrpprv19
	ProtectionGroupId *string `json:"ProtectionGroupId,omitempty" xml:"ProtectionGroupId,omitempty"`
	// The request ID. The ID is generated and forwarded by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the Code and Message fields to an API error.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateProtectionGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateProtectionGroupResponseBody) GoString() string {
	return s.String()
}

func (s *CreateProtectionGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateProtectionGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateProtectionGroupResponseBody) GetProtectionGroupId() *string {
	return s.ProtectionGroupId
}

func (s *CreateProtectionGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateProtectionGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateProtectionGroupResponseBody) SetCode(v string) *CreateProtectionGroupResponseBody {
	s.Code = &v
	return s
}

func (s *CreateProtectionGroupResponseBody) SetMessage(v string) *CreateProtectionGroupResponseBody {
	s.Message = &v
	return s
}

func (s *CreateProtectionGroupResponseBody) SetProtectionGroupId(v string) *CreateProtectionGroupResponseBody {
	s.ProtectionGroupId = &v
	return s
}

func (s *CreateProtectionGroupResponseBody) SetRequestId(v string) *CreateProtectionGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateProtectionGroupResponseBody) SetSuccess(v bool) *CreateProtectionGroupResponseBody {
	s.Success = &v
	return s
}

func (s *CreateProtectionGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
