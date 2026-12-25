// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayFileShareWatermarkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ModifyGatewayFileShareWatermarkResponseBody
	GetCode() *string
	SetMessage(v string) *ModifyGatewayFileShareWatermarkResponseBody
	GetMessage() *string
	SetRequestId(v string) *ModifyGatewayFileShareWatermarkResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyGatewayFileShareWatermarkResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *ModifyGatewayFileShareWatermarkResponseBody
	GetTaskId() *string
}

type ModifyGatewayFileShareWatermarkResponseBody struct {
	// The status code. A value of 200 indicates that the request is successful. Other values indicate that the request failed.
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
	// 1EDBC004-6B1C-4511-ACF5-0B4875BA****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The result of the request. The valid values are:
	//
	// - true: The request is successful.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// t-0001xv7je357xr6q****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ModifyGatewayFileShareWatermarkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayFileShareWatermarkResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) SetCode(v string) *ModifyGatewayFileShareWatermarkResponseBody {
	s.Code = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) SetMessage(v string) *ModifyGatewayFileShareWatermarkResponseBody {
	s.Message = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) SetRequestId(v string) *ModifyGatewayFileShareWatermarkResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) SetSuccess(v bool) *ModifyGatewayFileShareWatermarkResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) SetTaskId(v string) *ModifyGatewayFileShareWatermarkResponseBody {
	s.TaskId = &v
	return s
}

func (s *ModifyGatewayFileShareWatermarkResponseBody) Validate() error {
	return dara.Validate(s)
}
