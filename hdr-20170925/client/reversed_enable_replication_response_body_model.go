// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedEnableReplicationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ReversedEnableReplicationResponseBody
	GetCode() *string
	SetMessage(v string) *ReversedEnableReplicationResponseBody
	GetMessage() *string
	SetRequestId(v string) *ReversedEnableReplicationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ReversedEnableReplicationResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *ReversedEnableReplicationResponseBody
	GetTaskId() *string
}

type ReversedEnableReplicationResponseBody struct {
	// API return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Request ID.
	//
	// example:
	//
	// D5CF3A51-1F39-5B16-AC0C-AD9B632D100D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation succeeded.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// Job ID.
	//
	// example:
	//
	// t-0004ka624vrxwublmqw6
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ReversedEnableReplicationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReversedEnableReplicationResponseBody) GoString() string {
	return s.String()
}

func (s *ReversedEnableReplicationResponseBody) GetCode() *string {
	return s.Code
}

func (s *ReversedEnableReplicationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ReversedEnableReplicationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReversedEnableReplicationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ReversedEnableReplicationResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ReversedEnableReplicationResponseBody) SetCode(v string) *ReversedEnableReplicationResponseBody {
	s.Code = &v
	return s
}

func (s *ReversedEnableReplicationResponseBody) SetMessage(v string) *ReversedEnableReplicationResponseBody {
	s.Message = &v
	return s
}

func (s *ReversedEnableReplicationResponseBody) SetRequestId(v string) *ReversedEnableReplicationResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReversedEnableReplicationResponseBody) SetSuccess(v bool) *ReversedEnableReplicationResponseBody {
	s.Success = &v
	return s
}

func (s *ReversedEnableReplicationResponseBody) SetTaskId(v string) *ReversedEnableReplicationResponseBody {
	s.TaskId = &v
	return s
}

func (s *ReversedEnableReplicationResponseBody) Validate() error {
	return dara.Validate(s)
}
