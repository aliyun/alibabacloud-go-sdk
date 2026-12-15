// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeAgentForClusterResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpgradeAgentForClusterResponseBody
	GetRequestId() *string
	SetCode(v string) *UpgradeAgentForClusterResponseBody
	GetCode() *string
	SetData(v *UpgradeAgentForClusterResponseBodyData) *UpgradeAgentForClusterResponseBody
	GetData() *UpgradeAgentForClusterResponseBodyData
	SetMessage(v string) *UpgradeAgentForClusterResponseBody
	GetMessage() *string
}

type UpgradeAgentForClusterResponseBody struct {
	// The request ID, which can be used for end-to-end diagnostics.
	//
	// example:
	//
	// B149FD9C-ED5C-5765-B3AD-05AA4A4D64D7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status code.
	//
	// - If `code == Success`, the authorization is successful.
	//
	// - Other status codes indicate that the authorization failed. If the authorization failed, check the `message` field for the detailed fault information.
	//
	// example:
	//
	// Success
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The returned data.
	Data *UpgradeAgentForClusterResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error message.
	//
	// - If `code == Success`, this field is empty.
	//
	// - Otherwise, this field contains the request error message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s UpgradeAgentForClusterResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpgradeAgentForClusterResponseBody) GoString() string {
	return s.String()
}

func (s *UpgradeAgentForClusterResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpgradeAgentForClusterResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpgradeAgentForClusterResponseBody) GetData() *UpgradeAgentForClusterResponseBodyData {
	return s.Data
}

func (s *UpgradeAgentForClusterResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpgradeAgentForClusterResponseBody) SetRequestId(v string) *UpgradeAgentForClusterResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpgradeAgentForClusterResponseBody) SetCode(v string) *UpgradeAgentForClusterResponseBody {
	s.Code = &v
	return s
}

func (s *UpgradeAgentForClusterResponseBody) SetData(v *UpgradeAgentForClusterResponseBodyData) *UpgradeAgentForClusterResponseBody {
	s.Data = v
	return s
}

func (s *UpgradeAgentForClusterResponseBody) SetMessage(v string) *UpgradeAgentForClusterResponseBody {
	s.Message = &v
	return s
}

func (s *UpgradeAgentForClusterResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpgradeAgentForClusterResponseBodyData struct {
	// The task ID.
	//
	// You can use this task ID to call the GetAgentTask operation to check the task execution status.
	//
	// example:
	//
	// 7523e9e0ddc74d99a5236f4f4d5056e6
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
}

func (s UpgradeAgentForClusterResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpgradeAgentForClusterResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpgradeAgentForClusterResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *UpgradeAgentForClusterResponseBodyData) SetTaskId(v string) *UpgradeAgentForClusterResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *UpgradeAgentForClusterResponseBodyData) Validate() error {
	return dara.Validate(s)
}
