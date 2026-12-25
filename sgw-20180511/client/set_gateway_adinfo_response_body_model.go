// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewayADInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetGatewayADInfoResponseBody
	GetCode() *string
	SetMessage(v string) *SetGatewayADInfoResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetGatewayADInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SetGatewayADInfoResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *SetGatewayADInfoResponseBody
	GetTaskId() *string
}

type SetGatewayADInfoResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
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
	// The ID of the request.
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
	// The ID of the task.
	//
	// example:
	//
	// t-000c6hshwukkcfn****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s SetGatewayADInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetGatewayADInfoResponseBody) GoString() string {
	return s.String()
}

func (s *SetGatewayADInfoResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetGatewayADInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetGatewayADInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetGatewayADInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetGatewayADInfoResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *SetGatewayADInfoResponseBody) SetCode(v string) *SetGatewayADInfoResponseBody {
	s.Code = &v
	return s
}

func (s *SetGatewayADInfoResponseBody) SetMessage(v string) *SetGatewayADInfoResponseBody {
	s.Message = &v
	return s
}

func (s *SetGatewayADInfoResponseBody) SetRequestId(v string) *SetGatewayADInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetGatewayADInfoResponseBody) SetSuccess(v bool) *SetGatewayADInfoResponseBody {
	s.Success = &v
	return s
}

func (s *SetGatewayADInfoResponseBody) SetTaskId(v string) *SetGatewayADInfoResponseBody {
	s.TaskId = &v
	return s
}

func (s *SetGatewayADInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
