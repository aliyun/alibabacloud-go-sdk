// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClusterBasicInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeClusterBasicInfoRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *DescribeClusterBasicInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetTargetType(v string) *DescribeClusterBasicInfoRequest
	GetTargetType() *string
	SetType(v string) *DescribeClusterBasicInfoRequest
	GetType() *string
}

type DescribeClusterBasicInfoRequest struct {
	// The ID of the cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// c870ec78ecbcb41d2a35c679823ef****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The operation dimension for the target switch configuration. Valid values:
	//
	// - **Cluster**: cluster ID
	//
	// This parameter is required.
	//
	// example:
	//
	// Cluster
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The configuration type. Valid values:
	//
	// - **containerNetwork**: container network topology switch
	//
	// - **interceptionSwitch**: cluster micro-segmentation switch
	//
	// This parameter is required.
	//
	// example:
	//
	// containerNetwork
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeClusterBasicInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClusterBasicInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeClusterBasicInfoRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeClusterBasicInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClusterBasicInfoRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *DescribeClusterBasicInfoRequest) GetType() *string {
	return s.Type
}

func (s *DescribeClusterBasicInfoRequest) SetClusterId(v string) *DescribeClusterBasicInfoRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeClusterBasicInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeClusterBasicInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClusterBasicInfoRequest) SetTargetType(v string) *DescribeClusterBasicInfoRequest {
	s.TargetType = &v
	return s
}

func (s *DescribeClusterBasicInfoRequest) SetType(v string) *DescribeClusterBasicInfoRequest {
	s.Type = &v
	return s
}

func (s *DescribeClusterBasicInfoRequest) Validate() error {
	return dara.Validate(s)
}
