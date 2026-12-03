// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSecurityGroupMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteSecurityGroupMappingResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteSecurityGroupMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteSecurityGroupMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteSecurityGroupMappingResponseBody
	GetSuccess() *bool
}

type DeleteSecurityGroupMappingResponseBody struct {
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
	// The request ID. The ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteSecurityGroupMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSecurityGroupMappingResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSecurityGroupMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteSecurityGroupMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteSecurityGroupMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSecurityGroupMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteSecurityGroupMappingResponseBody) SetCode(v string) *DeleteSecurityGroupMappingResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteSecurityGroupMappingResponseBody) SetMessage(v string) *DeleteSecurityGroupMappingResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteSecurityGroupMappingResponseBody) SetRequestId(v string) *DeleteSecurityGroupMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSecurityGroupMappingResponseBody) SetSuccess(v bool) *DeleteSecurityGroupMappingResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteSecurityGroupMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
