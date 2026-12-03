// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateNetworkMappingResponseBody
	GetCode() *string
	SetMessage(v string) *CreateNetworkMappingResponseBody
	GetMessage() *string
	SetNetworkMappingId(v string) *CreateNetworkMappingResponseBody
	GetNetworkMappingId() *string
	SetRequestId(v string) *CreateNetworkMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateNetworkMappingResponseBody
	GetSuccess() *bool
}

type CreateNetworkMappingResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string representing the error code if the call fails.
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
	// The ID of the network mapping.
	//
	// example:
	//
	// nm-000lzfxh3rh93zxxz39h
	NetworkMappingId *string `json:"NetworkMappingId,omitempty" xml:"NetworkMappingId,omitempty"`
	// The ID of the request. The ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateNetworkMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkMappingResponseBody) GoString() string {
	return s.String()
}

func (s *CreateNetworkMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateNetworkMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateNetworkMappingResponseBody) GetNetworkMappingId() *string {
	return s.NetworkMappingId
}

func (s *CreateNetworkMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateNetworkMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateNetworkMappingResponseBody) SetCode(v string) *CreateNetworkMappingResponseBody {
	s.Code = &v
	return s
}

func (s *CreateNetworkMappingResponseBody) SetMessage(v string) *CreateNetworkMappingResponseBody {
	s.Message = &v
	return s
}

func (s *CreateNetworkMappingResponseBody) SetNetworkMappingId(v string) *CreateNetworkMappingResponseBody {
	s.NetworkMappingId = &v
	return s
}

func (s *CreateNetworkMappingResponseBody) SetRequestId(v string) *CreateNetworkMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateNetworkMappingResponseBody) SetSuccess(v bool) *CreateNetworkMappingResponseBody {
	s.Success = &v
	return s
}

func (s *CreateNetworkMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
