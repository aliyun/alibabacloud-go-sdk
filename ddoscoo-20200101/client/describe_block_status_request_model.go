// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBlockStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceIds(v []*string) *DescribeBlockStatusRequest
	GetInstanceIds() []*string
	SetResourceGroupId(v string) *DescribeBlockStatusRequest
	GetResourceGroupId() *string
}

type DescribeBlockStatusRequest struct {
	// The IDs of the Anti-DDoS Pro and Anti-DDoS Premium instances for which you want to query near-origin traffic diversion configurations.
	//
	// > You can call the [DescribeInstanceIds](https://help.aliyun.com/document_detail/157459.html) operation to query the IDs of all Anti-DDoS Pro and Anti-DDoS Premium instances.
	//
	// This parameter is required.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The ID of the resource group to which the Anti-DDoS Pro and Anti-DDoS Premium instance belongs in Resource Management.
	//
	// If this parameter is not specified, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeBlockStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBlockStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeBlockStatusRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *DescribeBlockStatusRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeBlockStatusRequest) SetInstanceIds(v []*string) *DescribeBlockStatusRequest {
	s.InstanceIds = v
	return s
}

func (s *DescribeBlockStatusRequest) SetResourceGroupId(v string) *DescribeBlockStatusRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeBlockStatusRequest) Validate() error {
	return dara.Validate(s)
}
