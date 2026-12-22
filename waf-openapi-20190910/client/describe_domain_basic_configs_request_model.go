// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainBasicConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessType(v string) *DescribeDomainBasicConfigsRequest
	GetAccessType() *string
	SetCloudNativeProductId(v int32) *DescribeDomainBasicConfigsRequest
	GetCloudNativeProductId() *int32
	SetDomainKey(v string) *DescribeDomainBasicConfigsRequest
	GetDomainKey() *string
	SetInstanceId(v string) *DescribeDomainBasicConfigsRequest
	GetInstanceId() *string
	SetPageNumber(v int32) *DescribeDomainBasicConfigsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDomainBasicConfigsRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeDomainBasicConfigsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeDomainBasicConfigsRequest
	GetResourceGroupId() *string
}

type DescribeDomainBasicConfigsRequest struct {
	// The access mode of the domain name. This parameter is used to query domain configurations that are added to WAF for protection by using the specified access mode. Valid values:
	//
	// - **waf-cloud-dns**: CNAME access.
	//
	// - **waf-cloud-native**: transparent access.
	//
	// If you do not specify this parameter, all domain configurations are queried.
	//
	// example:
	//
	// waf-cloud-dns
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The origin server type. This parameter is used to query domain configurations that are added to WAF for protection in transparent access mode by using the specified origin server type. Valid values:
	//
	// - **0**: ECS instance.
	//
	// - **1**: CLB instance.
	//
	// - **2**: ALB instance.
	//
	// If you do not specify this parameter, all domain configurations are queried.
	//
	// example:
	//
	// 0
	CloudNativeProductId *int32 `json:"CloudNativeProductId,omitempty" xml:"CloudNativeProductId,omitempty"`
	// The keyword of the domain name. This parameter is used to query domain configurations that contain the specified keyword.
	//
	// If you do not specify this parameter, all domain configurations are queried.
	//
	// example:
	//
	// aliyundoc
	DomainKey *string `json:"DomainKey,omitempty" xml:"DomainKey,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstanceInfo](https://help.aliyun.com/document_detail/140857.html) operation to query the ID of the current WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf-cn-tl32ast****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number for a paging query. Default value: **1**.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for a paging query. Default value: **10**.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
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
	// The ID of the resource group to which the website domain belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeDomainBasicConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainBasicConfigsRequest) GoString() string {
	return s.String()
}

func (s *DescribeDomainBasicConfigsRequest) GetAccessType() *string {
	return s.AccessType
}

func (s *DescribeDomainBasicConfigsRequest) GetCloudNativeProductId() *int32 {
	return s.CloudNativeProductId
}

func (s *DescribeDomainBasicConfigsRequest) GetDomainKey() *string {
	return s.DomainKey
}

func (s *DescribeDomainBasicConfigsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDomainBasicConfigsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDomainBasicConfigsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDomainBasicConfigsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeDomainBasicConfigsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeDomainBasicConfigsRequest) SetAccessType(v string) *DescribeDomainBasicConfigsRequest {
	s.AccessType = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetCloudNativeProductId(v int32) *DescribeDomainBasicConfigsRequest {
	s.CloudNativeProductId = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetDomainKey(v string) *DescribeDomainBasicConfigsRequest {
	s.DomainKey = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetInstanceId(v string) *DescribeDomainBasicConfigsRequest {
	s.InstanceId = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetPageNumber(v int32) *DescribeDomainBasicConfigsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetPageSize(v int32) *DescribeDomainBasicConfigsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetRegionId(v string) *DescribeDomainBasicConfigsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) SetResourceGroupId(v string) *DescribeDomainBasicConfigsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeDomainBasicConfigsRequest) Validate() error {
	return dara.Validate(s)
}
