// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNodeAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateNodeAttributeResponseBody
	GetRequestId() *string
	SetTaskId(v string) *UpdateNodeAttributeResponseBody
	GetTaskId() *string
}

type UpdateNodeAttributeResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 887FA855-89F4-5DB3-B305-C5879EC480E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The task ID. If the target settings of all nodes are the same as the current settings, no task is created and an empty string is returned.
	//
	// example:
	//
	// i158475611663639202234
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpdateNodeAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNodeAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNodeAttributeResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UpdateNodeAttributeResponseBody) SetRequestId(v string) *UpdateNodeAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNodeAttributeResponseBody) SetTaskId(v string) *UpdateNodeAttributeResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpdateNodeAttributeResponseBody) Validate() error {
	return dara.Validate(s)
}
