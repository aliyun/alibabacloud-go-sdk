// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSecurityGroupMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateSecurityGroupMappingResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateSecurityGroupMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateSecurityGroupMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateSecurityGroupMappingResponseBody
	GetSuccess() *bool
}

type UpdateSecurityGroupMappingResponseBody struct {
	// The return code. The value is 200 for a successful call, or a numeric string corresponding to the error code for a failed call.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful for a successful call, or the error description for a failed call.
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
	// Indicates whether the call is successful. If the value is false, the gateway maps it to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateSecurityGroupMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSecurityGroupMappingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSecurityGroupMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateSecurityGroupMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateSecurityGroupMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSecurityGroupMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateSecurityGroupMappingResponseBody) SetCode(v string) *UpdateSecurityGroupMappingResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateSecurityGroupMappingResponseBody) SetMessage(v string) *UpdateSecurityGroupMappingResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateSecurityGroupMappingResponseBody) SetRequestId(v string) *UpdateSecurityGroupMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSecurityGroupMappingResponseBody) SetSuccess(v bool) *UpdateSecurityGroupMappingResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateSecurityGroupMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
