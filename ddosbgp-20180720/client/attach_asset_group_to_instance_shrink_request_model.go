// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAttachAssetGroupToInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetGroupListShrink(v string) *AttachAssetGroupToInstanceShrinkRequest
	GetAssetGroupListShrink() *string
	SetInstanceId(v string) *AttachAssetGroupToInstanceShrinkRequest
	GetInstanceId() *string
	SetRegionId(v string) *AttachAssetGroupToInstanceShrinkRequest
	GetRegionId() *string
}

type AttachAssetGroupToInstanceShrinkRequest struct {
	// The information about the asset groups to associate.
	//
	// This parameter is required.
	AssetGroupListShrink *string `json:"AssetGroupList,omitempty" xml:"AssetGroupList,omitempty"`
	// The ID of the purchased Anti-DDoS Origin instance with which you want to associate the asset group. The ID is prefixed with ddosbgp-cn-.
	//
	// > You can call the [DescribeInstanceList](https://help.aliyun.com/document_detail/118698.html) operation to query the IDs of existing instances. If no available instance is found, purchase an instance on the Anti-DDoS Origin 2.0 buy page first.
	//
	// This parameter is required.
	//
	// example:
	//
	// ddosbgp-cn-n6w1r7nz****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the Anti-DDoS Origin instance.
	//
	// > You can call the [DescribeRegions](https://help.aliyun.com/document_detail/118703.html) operation to query all region IDs supported by Anti-DDoS Origin.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s AttachAssetGroupToInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s AttachAssetGroupToInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *AttachAssetGroupToInstanceShrinkRequest) GetAssetGroupListShrink() *string {
	return s.AssetGroupListShrink
}

func (s *AttachAssetGroupToInstanceShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AttachAssetGroupToInstanceShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AttachAssetGroupToInstanceShrinkRequest) SetAssetGroupListShrink(v string) *AttachAssetGroupToInstanceShrinkRequest {
	s.AssetGroupListShrink = &v
	return s
}

func (s *AttachAssetGroupToInstanceShrinkRequest) SetInstanceId(v string) *AttachAssetGroupToInstanceShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *AttachAssetGroupToInstanceShrinkRequest) SetRegionId(v string) *AttachAssetGroupToInstanceShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *AttachAssetGroupToInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
