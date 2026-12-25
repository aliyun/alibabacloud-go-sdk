// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewayDNSResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetGatewayDNSResponseBody
	GetCode() *string
	SetMessage(v string) *SetGatewayDNSResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetGatewayDNSResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SetGatewayDNSResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *SetGatewayDNSResponseBody
	GetTaskId() *string
}

type SetGatewayDNSResponseBody struct {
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
	// 89398CFB-4EB6-4C7E-BB3C-EF213AC8FA**
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000czaedx5koz578****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s SetGatewayDNSResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetGatewayDNSResponseBody) GoString() string {
	return s.String()
}

func (s *SetGatewayDNSResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetGatewayDNSResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetGatewayDNSResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetGatewayDNSResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetGatewayDNSResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *SetGatewayDNSResponseBody) SetCode(v string) *SetGatewayDNSResponseBody {
	s.Code = &v
	return s
}

func (s *SetGatewayDNSResponseBody) SetMessage(v string) *SetGatewayDNSResponseBody {
	s.Message = &v
	return s
}

func (s *SetGatewayDNSResponseBody) SetRequestId(v string) *SetGatewayDNSResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetGatewayDNSResponseBody) SetSuccess(v bool) *SetGatewayDNSResponseBody {
	s.Success = &v
	return s
}

func (s *SetGatewayDNSResponseBody) SetTaskId(v string) *SetGatewayDNSResponseBody {
	s.TaskId = &v
	return s
}

func (s *SetGatewayDNSResponseBody) Validate() error {
	return dara.Validate(s)
}
