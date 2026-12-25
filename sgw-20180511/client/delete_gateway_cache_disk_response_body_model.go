// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayCacheDiskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteGatewayCacheDiskResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteGatewayCacheDiskResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteGatewayCacheDiskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewayCacheDiskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteGatewayCacheDiskResponseBody
	GetTaskId() *string
}

type DeleteGatewayCacheDiskResponseBody struct {
	// The status code. A status code of 200 indicates that the request succeeded.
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
	// EEFC9927-B097-446D-8FDA-F848C8B2C9E3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request succeeded.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// t-0001xv7je357xv4s***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteGatewayCacheDiskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayCacheDiskResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewayCacheDiskResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewayCacheDiskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteGatewayCacheDiskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewayCacheDiskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewayCacheDiskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteGatewayCacheDiskResponseBody) SetCode(v string) *DeleteGatewayCacheDiskResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewayCacheDiskResponseBody) SetMessage(v string) *DeleteGatewayCacheDiskResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteGatewayCacheDiskResponseBody) SetRequestId(v string) *DeleteGatewayCacheDiskResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewayCacheDiskResponseBody) SetSuccess(v bool) *DeleteGatewayCacheDiskResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewayCacheDiskResponseBody) SetTaskId(v string) *DeleteGatewayCacheDiskResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteGatewayCacheDiskResponseBody) Validate() error {
	return dara.Validate(s)
}
