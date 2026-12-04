// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceIdListJsonString(v string) *ListInstancesRequest
	GetInstanceIdListJsonString() *string
	SetName(v string) *ListInstancesRequest
	GetName() *string
	SetNluServiceTypeListJsonString(v string) *ListInstancesRequest
	GetNluServiceTypeListJsonString() *string
	SetNumber(v string) *ListInstancesRequest
	GetNumber() *string
	SetPageNumber(v int32) *ListInstancesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListInstancesRequest
	GetPageSize() *int32
	SetStatus(v string) *ListInstancesRequest
	GetStatus() *string
	SetUnionInstanceId(v string) *ListInstancesRequest
	GetUnionInstanceId() *string
	SetUnionSource(v string) *ListInstancesRequest
	GetUnionSource() *string
}

type ListInstancesRequest struct {
	// The list of digital employee scenario IDs.
	//
	// example:
	//
	// ["e4bebxxxxxxxxxxx"]
	InstanceIdListJsonString *string `json:"InstanceIdListJsonString,omitempty" xml:"InstanceIdListJsonString,omitempty"`
	// The filter condition for the scenario name.
	//
	// example:
	//
	// Test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The NLU type and the filter condition for the source of dialog capabilities. If you do not specify this parameter, all sources are selected. Valid values:
	//
	// - MANAGED: Managed. **[Deprecated]**
	//
	// - AUTHORIZED: Authorized. Public cloud: Intelligent Robot service.
	//
	// - PROVIDED: Private. Configured by specifying the AccessKey ID, AccessKey secret, and chatEndpoint in the O&M console.
	//
	// - CCC_AUTHORIZED: Chatbot authorized by Cloud Call Center.
	//
	// - CCC_FUNCTION: Alibaba Cloud Function Compute.
	//
	// - SSE_FUNCTION: Streaming function service. Function Compute that supports Server-Sent Events (SSE), used to integrate with third-party large language model chatbots.
	//
	// - PROMPTS: Integrated with foundation models such as Qwen.
	//
	// - LOCAL: Apsara Stack. Local Chatbot.
	//
	// example:
	//
	// ["CCC_AUTHORIZED"]
	NluServiceTypeListJsonString *string `json:"NluServiceTypeListJsonString,omitempty" xml:"NluServiceTypeListJsonString,omitempty"`
	// The filter condition for the inbound number.
	//
	// example:
	//
	// 021xxxxxxx
	Number *string `json:"Number,omitempty" xml:"Number,omitempty"`
	// The page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The filter condition for the current scenario status. If you do not specify this parameter, all statuses are selected by default. Valid values:
	//
	// - DISABLED: Offline.
	//
	// - PUBLISHED: Published.
	//
	// example:
	//
	// PUBLISHED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The instance ID. If UnionSource is set to CCC, set UnionInstanceId to the ID of the Cloud Call Center instance.
	//
	// example:
	//
	// zhyl
	UnionInstanceId *string `json:"UnionInstanceId,omitempty" xml:"UnionInstanceId,omitempty"`
	// The source. Valid values:
	//
	// - CCC: Cloud Call Center.
	//
	// example:
	//
	// CCC
	UnionSource *string `json:"UnionSource,omitempty" xml:"UnionSource,omitempty"`
}

func (s ListInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListInstancesRequest) GetInstanceIdListJsonString() *string {
	return s.InstanceIdListJsonString
}

func (s *ListInstancesRequest) GetName() *string {
	return s.Name
}

func (s *ListInstancesRequest) GetNluServiceTypeListJsonString() *string {
	return s.NluServiceTypeListJsonString
}

func (s *ListInstancesRequest) GetNumber() *string {
	return s.Number
}

func (s *ListInstancesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListInstancesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListInstancesRequest) GetUnionInstanceId() *string {
	return s.UnionInstanceId
}

func (s *ListInstancesRequest) GetUnionSource() *string {
	return s.UnionSource
}

func (s *ListInstancesRequest) SetInstanceIdListJsonString(v string) *ListInstancesRequest {
	s.InstanceIdListJsonString = &v
	return s
}

func (s *ListInstancesRequest) SetName(v string) *ListInstancesRequest {
	s.Name = &v
	return s
}

func (s *ListInstancesRequest) SetNluServiceTypeListJsonString(v string) *ListInstancesRequest {
	s.NluServiceTypeListJsonString = &v
	return s
}

func (s *ListInstancesRequest) SetNumber(v string) *ListInstancesRequest {
	s.Number = &v
	return s
}

func (s *ListInstancesRequest) SetPageNumber(v int32) *ListInstancesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListInstancesRequest) SetPageSize(v int32) *ListInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *ListInstancesRequest) SetStatus(v string) *ListInstancesRequest {
	s.Status = &v
	return s
}

func (s *ListInstancesRequest) SetUnionInstanceId(v string) *ListInstancesRequest {
	s.UnionInstanceId = &v
	return s
}

func (s *ListInstancesRequest) SetUnionSource(v string) *ListInstancesRequest {
	s.UnionSource = &v
	return s
}

func (s *ListInstancesRequest) Validate() error {
	return dara.Validate(s)
}
