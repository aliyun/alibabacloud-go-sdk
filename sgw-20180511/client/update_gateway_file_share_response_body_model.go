// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayFileShareResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateGatewayFileShareResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateGatewayFileShareResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateGatewayFileShareResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateGatewayFileShareResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UpdateGatewayFileShareResponseBody
	GetTaskId() *string
}

type UpdateGatewayFileShareResponseBody struct {
	// The HTTP status code. A value of 200 indicates that the request was successful.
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
	// The ID of the request.
	//
	// example:
	//
	// EBAF769F-2E88-4D81-AF1E-A34FAACF9***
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
	// t-000avsri6tlyddgf****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpdateGatewayFileShareResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayFileShareResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateGatewayFileShareResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateGatewayFileShareResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateGatewayFileShareResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateGatewayFileShareResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateGatewayFileShareResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UpdateGatewayFileShareResponseBody) SetCode(v string) *UpdateGatewayFileShareResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateGatewayFileShareResponseBody) SetMessage(v string) *UpdateGatewayFileShareResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateGatewayFileShareResponseBody) SetRequestId(v string) *UpdateGatewayFileShareResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateGatewayFileShareResponseBody) SetSuccess(v bool) *UpdateGatewayFileShareResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateGatewayFileShareResponseBody) SetTaskId(v string) *UpdateGatewayFileShareResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpdateGatewayFileShareResponseBody) Validate() error {
	return dara.Validate(s)
}
