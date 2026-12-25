// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayLoggingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateGatewayLoggingResponseBody
	GetCode() *string
	SetMessage(v string) *CreateGatewayLoggingResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateGatewayLoggingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayLoggingResponseBody
	GetSuccess() *bool
}

type CreateGatewayLoggingResponseBody struct {
	// The status code. A status code of 200 indicates that the request succeeded.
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
	// 76109369-5729-467D-D4A3-1131A8DA****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call succeeded. Valid values:
	//
	// - true: The request succeeded.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateGatewayLoggingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayLoggingResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayLoggingResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayLoggingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateGatewayLoggingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayLoggingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayLoggingResponseBody) SetCode(v string) *CreateGatewayLoggingResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayLoggingResponseBody) SetMessage(v string) *CreateGatewayLoggingResponseBody {
	s.Message = &v
	return s
}

func (s *CreateGatewayLoggingResponseBody) SetRequestId(v string) *CreateGatewayLoggingResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayLoggingResponseBody) SetSuccess(v bool) *CreateGatewayLoggingResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayLoggingResponseBody) Validate() error {
	return dara.Validate(s)
}
