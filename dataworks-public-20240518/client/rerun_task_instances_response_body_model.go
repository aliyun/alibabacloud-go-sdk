// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRerunTaskInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RerunTaskInstancesResponseBody
	GetRequestId() *string
	SetSuccessInfo(v map[string]*SuccessInfoValue) *RerunTaskInstancesResponseBody
	GetSuccessInfo() map[string]*SuccessInfoValue
}

type RerunTaskInstancesResponseBody struct {
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 22C97E95-F023-56B5-8852-B1A77A1****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The results of the batch operation, with the task instance ID as the key. The Success field in each item indicates whether the rerun operation for the instance succeeded. If the operation fails, you can view the Message field for details.
	//
	// example:
	//
	// {"10001": {"Success": false, "Message": "The instance does not exist."}}
	SuccessInfo map[string]*SuccessInfoValue `json:"SuccessInfo,omitempty" xml:"SuccessInfo,omitempty"`
}

func (s RerunTaskInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RerunTaskInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *RerunTaskInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RerunTaskInstancesResponseBody) GetSuccessInfo() map[string]*SuccessInfoValue {
	return s.SuccessInfo
}

func (s *RerunTaskInstancesResponseBody) SetRequestId(v string) *RerunTaskInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *RerunTaskInstancesResponseBody) SetSuccessInfo(v map[string]*SuccessInfoValue) *RerunTaskInstancesResponseBody {
	s.SuccessInfo = v
	return s
}

func (s *RerunTaskInstancesResponseBody) Validate() error {
	return dara.Validate(s)
}
