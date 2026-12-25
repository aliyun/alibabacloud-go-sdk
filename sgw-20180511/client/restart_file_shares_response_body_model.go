// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestartFileSharesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RestartFileSharesResponseBody
	GetCode() *string
	SetMessage(v string) *RestartFileSharesResponseBody
	GetMessage() *string
	SetRequestId(v string) *RestartFileSharesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RestartFileSharesResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *RestartFileSharesResponseBody
	GetTaskId() *string
}

type RestartFileSharesResponseBody struct {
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
	// 89398CFB-4EB6-4C7E-BB3C-EF213AC8FA**
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000czaedx5koz578v***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s RestartFileSharesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RestartFileSharesResponseBody) GoString() string {
	return s.String()
}

func (s *RestartFileSharesResponseBody) GetCode() *string {
	return s.Code
}

func (s *RestartFileSharesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RestartFileSharesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RestartFileSharesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RestartFileSharesResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *RestartFileSharesResponseBody) SetCode(v string) *RestartFileSharesResponseBody {
	s.Code = &v
	return s
}

func (s *RestartFileSharesResponseBody) SetMessage(v string) *RestartFileSharesResponseBody {
	s.Message = &v
	return s
}

func (s *RestartFileSharesResponseBody) SetRequestId(v string) *RestartFileSharesResponseBody {
	s.RequestId = &v
	return s
}

func (s *RestartFileSharesResponseBody) SetSuccess(v bool) *RestartFileSharesResponseBody {
	s.Success = &v
	return s
}

func (s *RestartFileSharesResponseBody) SetTaskId(v string) *RestartFileSharesResponseBody {
	s.TaskId = &v
	return s
}

func (s *RestartFileSharesResponseBody) Validate() error {
	return dara.Validate(s)
}
