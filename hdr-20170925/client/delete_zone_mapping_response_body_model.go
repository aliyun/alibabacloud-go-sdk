// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteZoneMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteZoneMappingResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteZoneMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteZoneMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteZoneMappingResponseBody
	GetSuccess() *bool
}

type DeleteZoneMappingResponseBody struct {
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
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. If the value is false, the gateway maps the response to an API error based on the Code and Message values.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteZoneMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteZoneMappingResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteZoneMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteZoneMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteZoneMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteZoneMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteZoneMappingResponseBody) SetCode(v string) *DeleteZoneMappingResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteZoneMappingResponseBody) SetMessage(v string) *DeleteZoneMappingResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteZoneMappingResponseBody) SetRequestId(v string) *DeleteZoneMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteZoneMappingResponseBody) SetSuccess(v bool) *DeleteZoneMappingResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteZoneMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
