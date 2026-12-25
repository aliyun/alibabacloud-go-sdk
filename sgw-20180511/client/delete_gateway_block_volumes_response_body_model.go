// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayBlockVolumesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteGatewayBlockVolumesResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteGatewayBlockVolumesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteGatewayBlockVolumesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayBlockVolumesResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteGatewayBlockVolumesResponseBody
	GetTaskId() *string
}

type DeleteGatewayBlockVolumesResponseBody struct {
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
	// successsful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 151BB31D-571D-4BB9-9A02-D4210E5BF5DB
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
	// t-0000iwdggbhaordhk***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteGatewayBlockVolumesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayBlockVolumesResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayBlockVolumesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayBlockVolumesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteGatewayBlockVolumesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayBlockVolumesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayBlockVolumesResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteGatewayBlockVolumesResponseBody) SetCode(v string) *DeleteGatewayBlockVolumesResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayBlockVolumesResponseBody) SetMessage(v string) *DeleteGatewayBlockVolumesResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteGatewayBlockVolumesResponseBody) SetRequestId(v string) *DeleteGatewayBlockVolumesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayBlockVolumesResponseBody) SetSuccess(v bool) *DeleteGatewayBlockVolumesResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayBlockVolumesResponseBody) SetTaskId(v string) *DeleteGatewayBlockVolumesResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteGatewayBlockVolumesResponseBody) Validate() error {
	return dara.Validate(s)
}
