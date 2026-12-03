// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNetworkMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteNetworkMappingResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteNetworkMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteNetworkMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteNetworkMappingResponseBody
	GetSuccess() *bool
}

type DeleteNetworkMappingResponseBody struct {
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
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteNetworkMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteNetworkMappingResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteNetworkMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteNetworkMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteNetworkMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteNetworkMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteNetworkMappingResponseBody) SetCode(v string) *DeleteNetworkMappingResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteNetworkMappingResponseBody) SetMessage(v string) *DeleteNetworkMappingResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteNetworkMappingResponseBody) SetRequestId(v string) *DeleteNetworkMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteNetworkMappingResponseBody) SetSuccess(v bool) *DeleteNetworkMappingResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteNetworkMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
