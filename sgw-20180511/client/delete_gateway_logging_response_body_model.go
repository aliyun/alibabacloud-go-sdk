// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayLoggingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteGatewayLoggingResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteGatewayLoggingResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteGatewayLoggingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayLoggingResponseBody
	GetSuccess() *bool
}

type DeleteGatewayLoggingResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// E66BF56E-068D-4308-A2D8-7FBBCE22E812
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteGatewayLoggingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayLoggingResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayLoggingResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayLoggingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteGatewayLoggingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayLoggingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayLoggingResponseBody) SetCode(v string) *DeleteGatewayLoggingResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayLoggingResponseBody) SetMessage(v string) *DeleteGatewayLoggingResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteGatewayLoggingResponseBody) SetRequestId(v string) *DeleteGatewayLoggingResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayLoggingResponseBody) SetSuccess(v bool) *DeleteGatewayLoggingResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayLoggingResponseBody) Validate() error {
	return dara.Validate(s)
}
