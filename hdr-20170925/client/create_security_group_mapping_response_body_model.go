// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSecurityGroupMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateSecurityGroupMappingResponseBody
	GetCode() *string
	SetMessage(v string) *CreateSecurityGroupMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateSecurityGroupMappingResponseBody
	GetRequestId() *string
	SetSecurityGroupMappingId(v string) *CreateSecurityGroupMappingResponseBody
	GetSecurityGroupMappingId() *string
	SetSuccess(v bool) *CreateSecurityGroupMappingResponseBody
	GetSuccess() *bool
}

type CreateSecurityGroupMappingResponseBody struct {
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
	// The request ID. It is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The security group mapping ID.
	//
	// example:
	//
	// nm-000s6m4oayoga6446ago
	SecurityGroupMappingId *string `json:"SecurityGroupMappingId,omitempty" xml:"SecurityGroupMappingId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateSecurityGroupMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSecurityGroupMappingResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSecurityGroupMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateSecurityGroupMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateSecurityGroupMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSecurityGroupMappingResponseBody) GetSecurityGroupMappingId() *string {
	return s.SecurityGroupMappingId
}

func (s *CreateSecurityGroupMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateSecurityGroupMappingResponseBody) SetCode(v string) *CreateSecurityGroupMappingResponseBody {
	s.Code = &v
	return s
}

func (s *CreateSecurityGroupMappingResponseBody) SetMessage(v string) *CreateSecurityGroupMappingResponseBody {
	s.Message = &v
	return s
}

func (s *CreateSecurityGroupMappingResponseBody) SetRequestId(v string) *CreateSecurityGroupMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSecurityGroupMappingResponseBody) SetSecurityGroupMappingId(v string) *CreateSecurityGroupMappingResponseBody {
	s.SecurityGroupMappingId = &v
	return s
}

func (s *CreateSecurityGroupMappingResponseBody) SetSuccess(v bool) *CreateSecurityGroupMappingResponseBody {
	s.Success = &v
	return s
}

func (s *CreateSecurityGroupMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
