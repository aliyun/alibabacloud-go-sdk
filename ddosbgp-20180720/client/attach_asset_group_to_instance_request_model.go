// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAttachAssetGroupToInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetGroupList(v []*AttachAssetGroupToInstanceRequestAssetGroupList) *AttachAssetGroupToInstanceRequest
	GetAssetGroupList() []*AttachAssetGroupToInstanceRequestAssetGroupList
	SetInstanceId(v string) *AttachAssetGroupToInstanceRequest
	GetInstanceId() *string
	SetRegionId(v string) *AttachAssetGroupToInstanceRequest
	GetRegionId() *string
}

type AttachAssetGroupToInstanceRequest struct {
	// The information about the asset groups to associate.
	//
	// This parameter is required.
	AssetGroupList []*AttachAssetGroupToInstanceRequestAssetGroupList `json:"AssetGroupList,omitempty" xml:"AssetGroupList,omitempty" type:"Repeated"`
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

func (s AttachAssetGroupToInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s AttachAssetGroupToInstanceRequest) GoString() string {
	return s.String()
}

func (s *AttachAssetGroupToInstanceRequest) GetAssetGroupList() []*AttachAssetGroupToInstanceRequestAssetGroupList {
	return s.AssetGroupList
}

func (s *AttachAssetGroupToInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AttachAssetGroupToInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AttachAssetGroupToInstanceRequest) SetAssetGroupList(v []*AttachAssetGroupToInstanceRequestAssetGroupList) *AttachAssetGroupToInstanceRequest {
	s.AssetGroupList = v
	return s
}

func (s *AttachAssetGroupToInstanceRequest) SetInstanceId(v string) *AttachAssetGroupToInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *AttachAssetGroupToInstanceRequest) SetRegionId(v string) *AttachAssetGroupToInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *AttachAssetGroupToInstanceRequest) Validate() error {
	if s.AssetGroupList != nil {
		for _, item := range s.AssetGroupList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AttachAssetGroupToInstanceRequestAssetGroupList struct {
	// The UID of the member accounts to which the asset group belongs.
	//
	// example:
	//
	// 1743970208320***
	MemberUid *string `json:"MemberUid,omitempty" xml:"MemberUid,omitempty"`
	// The ID of the asset instance to add. For WAF, this parameter specifies the WAF instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-test-001
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The region ID of the asset instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The type of the asset group.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AttachAssetGroupToInstanceRequestAssetGroupList) String() string {
	return dara.Prettify(s)
}

func (s AttachAssetGroupToInstanceRequestAssetGroupList) GoString() string {
	return s.String()
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) GetMemberUid() *string {
	return s.MemberUid
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) GetName() *string {
	return s.Name
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) GetRegion() *string {
	return s.Region
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) GetType() *string {
	return s.Type
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) SetMemberUid(v string) *AttachAssetGroupToInstanceRequestAssetGroupList {
	s.MemberUid = &v
	return s
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) SetName(v string) *AttachAssetGroupToInstanceRequestAssetGroupList {
	s.Name = &v
	return s
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) SetRegion(v string) *AttachAssetGroupToInstanceRequestAssetGroupList {
	s.Region = &v
	return s
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) SetType(v string) *AttachAssetGroupToInstanceRequestAssetGroupList {
	s.Type = &v
	return s
}

func (s *AttachAssetGroupToInstanceRequestAssetGroupList) Validate() error {
	return dara.Validate(s)
}
