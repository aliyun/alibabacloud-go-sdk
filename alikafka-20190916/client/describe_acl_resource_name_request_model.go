// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAclResourceNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclResourcePatternType(v string) *DescribeAclResourceNameRequest
	GetAclResourcePatternType() *string
	SetAclResourceType(v string) *DescribeAclResourceNameRequest
	GetAclResourceType() *string
	SetInstanceId(v string) *DescribeAclResourceNameRequest
	GetInstanceId() *string
	SetRegionId(v string) *DescribeAclResourceNameRequest
	GetRegionId() *string
}

type DescribeAclResourceNameRequest struct {
	// The matching pattern. Valid values:
	//
	// - LITERAL: Exact match.
	//
	// - PREFIXED: Prefix match.
	//
	// This parameter is required.
	//
	// example:
	//
	// LITERAL
	AclResourcePatternType *string `json:"AclResourcePatternType,omitempty" xml:"AclResourcePatternType,omitempty"`
	// The resource type. Valid values:
	//
	// - **Topic**: Message topic.
	//
	// - **Group**: Consumer group.
	//
	// - **Cluster**: Instance.
	//
	// - **TransactionalId**: Transaction ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// Topic
	AclResourceType *string `json:"AclResourceType,omitempty" xml:"AclResourceType,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alikafka_post-cn-mp919o4v****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeAclResourceNameRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAclResourceNameRequest) GoString() string {
	return s.String()
}

func (s *DescribeAclResourceNameRequest) GetAclResourcePatternType() *string {
	return s.AclResourcePatternType
}

func (s *DescribeAclResourceNameRequest) GetAclResourceType() *string {
	return s.AclResourceType
}

func (s *DescribeAclResourceNameRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeAclResourceNameRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAclResourceNameRequest) SetAclResourcePatternType(v string) *DescribeAclResourceNameRequest {
	s.AclResourcePatternType = &v
	return s
}

func (s *DescribeAclResourceNameRequest) SetAclResourceType(v string) *DescribeAclResourceNameRequest {
	s.AclResourceType = &v
	return s
}

func (s *DescribeAclResourceNameRequest) SetInstanceId(v string) *DescribeAclResourceNameRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeAclResourceNameRequest) SetRegionId(v string) *DescribeAclResourceNameRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAclResourceNameRequest) Validate() error {
	return dara.Validate(s)
}
