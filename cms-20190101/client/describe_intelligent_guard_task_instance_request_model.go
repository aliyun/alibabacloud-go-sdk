// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntelligentGuardTaskInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGuardType(v string) *DescribeIntelligentGuardTaskInstanceRequest
	GetGuardType() *string
	SetInstanceId(v string) *DescribeIntelligentGuardTaskInstanceRequest
	GetInstanceId() *string
	SetPageNumber(v int32) *DescribeIntelligentGuardTaskInstanceRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeIntelligentGuardTaskInstanceRequest
	GetPageSize() *int32
	SetTaskId(v string) *DescribeIntelligentGuardTaskInstanceRequest
	GetTaskId() *string
}

type DescribeIntelligentGuardTaskInstanceRequest struct {
	// The identifier of the protection type, which is used to filter instances that have protection records of this type. The returned list of protection statuses may still include other protection types for the instance.
	//
	// example:
	//
	// NetOutRatePercentageRaise
	GuardType *string `json:"GuardType,omitempty" xml:"GuardType,omitempty"`
	// The ID of the protected instance, which is used to filter the specific instance.
	//
	// example:
	//
	// eip-bp1example00000000000
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number to return. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of instance IDs to return per page. The instance IDs are deduplicated before pagination. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID (UUID) of the intelligent protection task, which is used to filter the instances protected by the task.
	//
	// example:
	//
	// 2fdcdb67-1d4c-4182-b5fe-0c13bb870ec4
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeIntelligentGuardTaskInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentGuardTaskInstanceRequest) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) GetGuardType() *string {
	return s.GuardType
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) SetGuardType(v string) *DescribeIntelligentGuardTaskInstanceRequest {
	s.GuardType = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) SetInstanceId(v string) *DescribeIntelligentGuardTaskInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) SetPageNumber(v int32) *DescribeIntelligentGuardTaskInstanceRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) SetPageSize(v int32) *DescribeIntelligentGuardTaskInstanceRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) SetTaskId(v string) *DescribeIntelligentGuardTaskInstanceRequest {
	s.TaskId = &v
	return s
}

func (s *DescribeIntelligentGuardTaskInstanceRequest) Validate() error {
	return dara.Validate(s)
}
