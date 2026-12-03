// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNetworkMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateNetworkMappingResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateNetworkMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateNetworkMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateNetworkMappingResponseBody
	GetSuccess() *bool
}

type UpdateNetworkMappingResponseBody struct {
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
	// The request ID. It is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateNetworkMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNetworkMappingResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNetworkMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateNetworkMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateNetworkMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNetworkMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateNetworkMappingResponseBody) SetCode(v string) *UpdateNetworkMappingResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateNetworkMappingResponseBody) SetMessage(v string) *UpdateNetworkMappingResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateNetworkMappingResponseBody) SetRequestId(v string) *UpdateNetworkMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNetworkMappingResponseBody) SetSuccess(v bool) *UpdateNetworkMappingResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateNetworkMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
