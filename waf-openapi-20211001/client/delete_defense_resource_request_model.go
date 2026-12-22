// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDefenseResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *DeleteDefenseResourceRequest
	GetDryRun() *bool
	SetInstanceId(v string) *DeleteDefenseResourceRequest
	GetInstanceId() *string
	SetRegionId(v string) *DeleteDefenseResourceRequest
	GetRegionId() *string
	SetResource(v string) *DeleteDefenseResourceRequest
	GetResource() *string
	SetResourceManagerResourceGroupId(v string) *DeleteDefenseResourceRequest
	GetResourceManagerResourceGroupId() *string
}

type DeleteDefenseResourceRequest struct {
	// Specifies whether to enable the dry run mode. If this parameter is not specified, a normal request is initiated. Valid values:
	//
	// - **true**: Initiates a dry run request to only check whether the request meets the execution conditions without performing the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the error code Defense.Control.DryRunOperation is returned.
	//
	// - **false**: Initiates a normal request. The specified operation is performed if the check succeeds.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_v2_public_cn-9lb*******
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The name of the protected object.
	//
	// This parameter is required.
	//
	// example:
	//
	// zhh*****.test.top-clb7
	Resource *string `json:"Resource,omitempty" xml:"Resource,omitempty"`
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-acfm***q
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
}

func (s DeleteDefenseResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDefenseResourceRequest) GoString() string {
	return s.String()
}

func (s *DeleteDefenseResourceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteDefenseResourceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DeleteDefenseResourceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteDefenseResourceRequest) GetResource() *string {
	return s.Resource
}

func (s *DeleteDefenseResourceRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *DeleteDefenseResourceRequest) SetDryRun(v bool) *DeleteDefenseResourceRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteDefenseResourceRequest) SetInstanceId(v string) *DeleteDefenseResourceRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteDefenseResourceRequest) SetRegionId(v string) *DeleteDefenseResourceRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteDefenseResourceRequest) SetResource(v string) *DeleteDefenseResourceRequest {
	s.Resource = &v
	return s
}

func (s *DeleteDefenseResourceRequest) SetResourceManagerResourceGroupId(v string) *DeleteDefenseResourceRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *DeleteDefenseResourceRequest) Validate() error {
	return dara.Validate(s)
}
