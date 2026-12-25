// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayFileSharesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteGatewayFileSharesResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteGatewayFileSharesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteGatewayFileSharesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayFileSharesResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteGatewayFileSharesResponseBody
	GetTaskId() *string
}

type DeleteGatewayFileSharesResponseBody struct {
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
	// The ID of the request.
	//
	// example:
	//
	// t-000czaedx5koz578vk**
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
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

func (s DeleteGatewayFileSharesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayFileSharesResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayFileSharesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayFileSharesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteGatewayFileSharesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayFileSharesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayFileSharesResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteGatewayFileSharesResponseBody) SetCode(v string) *DeleteGatewayFileSharesResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayFileSharesResponseBody) SetMessage(v string) *DeleteGatewayFileSharesResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteGatewayFileSharesResponseBody) SetRequestId(v string) *DeleteGatewayFileSharesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayFileSharesResponseBody) SetSuccess(v bool) *DeleteGatewayFileSharesResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayFileSharesResponseBody) SetTaskId(v string) *DeleteGatewayFileSharesResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteGatewayFileSharesResponseBody) Validate() error {
	return dara.Validate(s)
}
