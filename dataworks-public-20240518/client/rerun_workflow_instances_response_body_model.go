// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRerunWorkflowInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOperationId(v string) *RerunWorkflowInstancesResponseBody
	GetOperationId() *string
	SetRequestId(v string) *RerunWorkflowInstancesResponseBody
	GetRequestId() *string
}

type RerunWorkflowInstancesResponseBody struct {
	// The ID of the asynchronous rerun operation. Pass this ID as the `OperationId` parameter to [GetRerunWorkflowInstancesResult](https://api.aliyun.com/document/dataworks-public/2024-05-18/GetRerunWorkflowInstancesResult) to query the rerun result.
	//
	// example:
	//
	// e15ad21c-b0e9-4792-8f55-b037xxxxxxxx
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 22C97E95-F023-56B5-8852-B1A77A17XXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RerunWorkflowInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RerunWorkflowInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *RerunWorkflowInstancesResponseBody) GetOperationId() *string {
	return s.OperationId
}

func (s *RerunWorkflowInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RerunWorkflowInstancesResponseBody) SetOperationId(v string) *RerunWorkflowInstancesResponseBody {
	s.OperationId = &v
	return s
}

func (s *RerunWorkflowInstancesResponseBody) SetRequestId(v string) *RerunWorkflowInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *RerunWorkflowInstancesResponseBody) Validate() error {
	return dara.Validate(s)
}
