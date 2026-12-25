// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayBlockVolumeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateGatewayBlockVolumeResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateGatewayBlockVolumeResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateGatewayBlockVolumeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateGatewayBlockVolumeResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UpdateGatewayBlockVolumeResponseBody
	GetTaskId() *string
}

type UpdateGatewayBlockVolumeResponseBody struct {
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
	// t-000avsri6tlyddgfe***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpdateGatewayBlockVolumeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayBlockVolumeResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateGatewayBlockVolumeResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateGatewayBlockVolumeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateGatewayBlockVolumeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateGatewayBlockVolumeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateGatewayBlockVolumeResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UpdateGatewayBlockVolumeResponseBody) SetCode(v string) *UpdateGatewayBlockVolumeResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateGatewayBlockVolumeResponseBody) SetMessage(v string) *UpdateGatewayBlockVolumeResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateGatewayBlockVolumeResponseBody) SetRequestId(v string) *UpdateGatewayBlockVolumeResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateGatewayBlockVolumeResponseBody) SetSuccess(v bool) *UpdateGatewayBlockVolumeResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateGatewayBlockVolumeResponseBody) SetTaskId(v string) *UpdateGatewayBlockVolumeResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpdateGatewayBlockVolumeResponseBody) Validate() error {
	return dara.Validate(s)
}
