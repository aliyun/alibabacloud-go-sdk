// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayFileShareResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateGatewayFileShareResponseBody
	GetCode() *string
	SetMessage(v string) *CreateGatewayFileShareResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateGatewayFileShareResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayFileShareResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CreateGatewayFileShareResponseBody
	GetTaskId() *string
}

type CreateGatewayFileShareResponseBody struct {
	// The HTTP status code. A status code of 200 indicates that the request is successful.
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
	// F8B59F29-453D-49BF-8673-EEB8F9F2D5C6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000eg44nmxbsh3qk***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateGatewayFileShareResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayFileShareResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayFileShareResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayFileShareResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateGatewayFileShareResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayFileShareResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayFileShareResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateGatewayFileShareResponseBody) SetCode(v string) *CreateGatewayFileShareResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayFileShareResponseBody) SetMessage(v string) *CreateGatewayFileShareResponseBody {
	s.Message = &v
	return s
}

func (s *CreateGatewayFileShareResponseBody) SetRequestId(v string) *CreateGatewayFileShareResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayFileShareResponseBody) SetSuccess(v bool) *CreateGatewayFileShareResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayFileShareResponseBody) SetTaskId(v string) *CreateGatewayFileShareResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateGatewayFileShareResponseBody) Validate() error {
	return dara.Validate(s)
}
