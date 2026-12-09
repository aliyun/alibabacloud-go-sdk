// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionEntitiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v string) *DescribeProtectionEntitiesRequest
	GetGroupId() *string
	SetInstanceId(v string) *DescribeProtectionEntitiesRequest
	GetInstanceId() *string
	SetInstanceName(v string) *DescribeProtectionEntitiesRequest
	GetInstanceName() *string
	SetPageNumber(v int32) *DescribeProtectionEntitiesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeProtectionEntitiesRequest
	GetPageSize() *int32
	SetProtectionInstanceId(v string) *DescribeProtectionEntitiesRequest
	GetProtectionInstanceId() *string
	SetStatuses(v string) *DescribeProtectionEntitiesRequest
	GetStatuses() *string
}

type DescribeProtectionEntitiesRequest struct {
	// The ID of the protection group.
	//
	// example:
	//
	// pg-0000000000001
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The instance ID of the production instance.
	//
	// example:
	//
	// i-000000001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the production instance.
	//
	// example:
	//
	// iz001
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The instance ID of the protected instance.
	//
	// example:
	//
	// pi-0000000000001
	ProtectionInstanceId *string `json:"ProtectionInstanceId,omitempty" xml:"ProtectionInstanceId,omitempty"`
	// The instance status of the protected instances. Refer to the output.
	//
	// example:
	//
	// replicating
	Statuses *string `json:"Statuses,omitempty" xml:"Statuses,omitempty"`
}

func (s DescribeProtectionEntitiesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionEntitiesRequest) GoString() string {
	return s.String()
}

func (s *DescribeProtectionEntitiesRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeProtectionEntitiesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeProtectionEntitiesRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeProtectionEntitiesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeProtectionEntitiesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeProtectionEntitiesRequest) GetProtectionInstanceId() *string {
	return s.ProtectionInstanceId
}

func (s *DescribeProtectionEntitiesRequest) GetStatuses() *string {
	return s.Statuses
}

func (s *DescribeProtectionEntitiesRequest) SetGroupId(v string) *DescribeProtectionEntitiesRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) SetInstanceId(v string) *DescribeProtectionEntitiesRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) SetInstanceName(v string) *DescribeProtectionEntitiesRequest {
	s.InstanceName = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) SetPageNumber(v int32) *DescribeProtectionEntitiesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) SetPageSize(v int32) *DescribeProtectionEntitiesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) SetProtectionInstanceId(v string) *DescribeProtectionEntitiesRequest {
	s.ProtectionInstanceId = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) SetStatuses(v string) *DescribeProtectionEntitiesRequest {
	s.Statuses = &v
	return s
}

func (s *DescribeProtectionEntitiesRequest) Validate() error {
	return dara.Validate(s)
}
