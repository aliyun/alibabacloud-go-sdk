// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerGatewayRemoteSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *TriggerGatewayRemoteSyncResponseBody
	GetCode() *string
	SetMessage(v string) *TriggerGatewayRemoteSyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *TriggerGatewayRemoteSyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TriggerGatewayRemoteSyncResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *TriggerGatewayRemoteSyncResponseBody
	GetTaskId() *string
}

type TriggerGatewayRemoteSyncResponseBody struct {
	// The status code. The status code 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 29BD52E7-CF30-418F-A240-E15A9351****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// 	- true
	//
	// 	- false
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000avsri6tlyddgf****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s TriggerGatewayRemoteSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TriggerGatewayRemoteSyncResponseBody) GoString() string {
	return s.String()
}

func (s *TriggerGatewayRemoteSyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *TriggerGatewayRemoteSyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *TriggerGatewayRemoteSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TriggerGatewayRemoteSyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TriggerGatewayRemoteSyncResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *TriggerGatewayRemoteSyncResponseBody) SetCode(v string) *TriggerGatewayRemoteSyncResponseBody {
	s.Code = &v
	return s
}

func (s *TriggerGatewayRemoteSyncResponseBody) SetMessage(v string) *TriggerGatewayRemoteSyncResponseBody {
	s.Message = &v
	return s
}

func (s *TriggerGatewayRemoteSyncResponseBody) SetRequestId(v string) *TriggerGatewayRemoteSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *TriggerGatewayRemoteSyncResponseBody) SetSuccess(v bool) *TriggerGatewayRemoteSyncResponseBody {
	s.Success = &v
	return s
}

func (s *TriggerGatewayRemoteSyncResponseBody) SetTaskId(v string) *TriggerGatewayRemoteSyncResponseBody {
	s.TaskId = &v
	return s
}

func (s *TriggerGatewayRemoteSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
