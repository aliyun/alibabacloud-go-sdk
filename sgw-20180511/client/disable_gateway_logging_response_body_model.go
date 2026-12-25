// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableGatewayLoggingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DisableGatewayLoggingResponseBody
	GetCode() *string
	SetMessage(v string) *DisableGatewayLoggingResponseBody
	GetMessage() *string
	SetRequestId(v string) *DisableGatewayLoggingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DisableGatewayLoggingResponseBody
	GetSuccess() *bool
}

type DisableGatewayLoggingResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The message that is returned.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 25288205-A591-4AA9-ACF8-427E8727A9D3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DisableGatewayLoggingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableGatewayLoggingResponseBody) GoString() string {
	return s.String()
}

func (s *DisableGatewayLoggingResponseBody) GetCode() *string {
	return s.Code
}

func (s *DisableGatewayLoggingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DisableGatewayLoggingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableGatewayLoggingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DisableGatewayLoggingResponseBody) SetCode(v string) *DisableGatewayLoggingResponseBody {
	s.Code = &v
	return s
}

func (s *DisableGatewayLoggingResponseBody) SetMessage(v string) *DisableGatewayLoggingResponseBody {
	s.Message = &v
	return s
}

func (s *DisableGatewayLoggingResponseBody) SetRequestId(v string) *DisableGatewayLoggingResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableGatewayLoggingResponseBody) SetSuccess(v bool) *DisableGatewayLoggingResponseBody {
	s.Success = &v
	return s
}

func (s *DisableGatewayLoggingResponseBody) Validate() error {
	return dara.Validate(s)
}
