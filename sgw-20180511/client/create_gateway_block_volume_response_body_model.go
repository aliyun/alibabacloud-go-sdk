// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayBlockVolumeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateGatewayBlockVolumeResponseBody
	GetCode() *string
	SetMessage(v string) *CreateGatewayBlockVolumeResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateGatewayBlockVolumeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayBlockVolumeResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CreateGatewayBlockVolumeResponseBody
	GetTaskId() *string
}

type CreateGatewayBlockVolumeResponseBody struct {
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
	// The ID of the request.
	//
	// example:
	//
	// 9083F167-95B1-4B40-B2CD-70DE068EC3**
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
	// t-000c6hshwukkbtxrb***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateGatewayBlockVolumeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayBlockVolumeResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayBlockVolumeResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayBlockVolumeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateGatewayBlockVolumeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayBlockVolumeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayBlockVolumeResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateGatewayBlockVolumeResponseBody) SetCode(v string) *CreateGatewayBlockVolumeResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayBlockVolumeResponseBody) SetMessage(v string) *CreateGatewayBlockVolumeResponseBody {
	s.Message = &v
	return s
}

func (s *CreateGatewayBlockVolumeResponseBody) SetRequestId(v string) *CreateGatewayBlockVolumeResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayBlockVolumeResponseBody) SetSuccess(v bool) *CreateGatewayBlockVolumeResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayBlockVolumeResponseBody) SetTaskId(v string) *CreateGatewayBlockVolumeResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateGatewayBlockVolumeResponseBody) Validate() error {
	return dara.Validate(s)
}
