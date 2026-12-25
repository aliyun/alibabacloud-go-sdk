// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteGatewayResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteGatewayResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteGatewayResponseBody
	GetTaskId() *string
}

type DeleteGatewayResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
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
	// 151BB31D-571D-4BB9-9A02-D4210E5B****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0000iwdggbhaordh****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteGatewayResponseBody) SetCode(v string) *DeleteGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetMessage(v string) *DeleteGatewayResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetRequestId(v string) *DeleteGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetSuccess(v bool) *DeleteGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayResponseBody) SetTaskId(v string) *DeleteGatewayResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteGatewayResponseBody) Validate() error {
	return dara.Validate(s)
}
