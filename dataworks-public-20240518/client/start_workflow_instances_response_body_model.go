// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartWorkflowInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StartWorkflowInstancesResponseBody
	GetRequestId() *string
	SetSuccessInfo(v map[string]*SuccessInfoValue) *StartWorkflowInstancesResponseBody
	GetSuccessInfo() map[string]*SuccessInfoValue
}

type StartWorkflowInstancesResponseBody struct {
	// The request ID. You can use this ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 22C97E95-F023-56B5-8852-B1A77A17****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The results of the batch start operation, where each key is a workflow instance ID. For each item, the `Success` field indicates whether the operation on the instance succeeded, and the `Message` field provides the result description.
	//
	// example:
	//
	// {"10001": {"Success": false, "Message": "The instance does not exist."}}
	SuccessInfo map[string]*SuccessInfoValue `json:"SuccessInfo,omitempty" xml:"SuccessInfo,omitempty"`
}

func (s StartWorkflowInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StartWorkflowInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *StartWorkflowInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StartWorkflowInstancesResponseBody) GetSuccessInfo() map[string]*SuccessInfoValue {
	return s.SuccessInfo
}

func (s *StartWorkflowInstancesResponseBody) SetRequestId(v string) *StartWorkflowInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *StartWorkflowInstancesResponseBody) SetSuccessInfo(v map[string]*SuccessInfoValue) *StartWorkflowInstancesResponseBody {
	s.SuccessInfo = v
	return s
}

func (s *StartWorkflowInstancesResponseBody) Validate() error {
	return dara.Validate(s)
}
