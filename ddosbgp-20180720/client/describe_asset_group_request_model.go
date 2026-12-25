// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAssetGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *DescribeAssetGroupRequest
	GetName() *string
	SetPageNo(v int32) *DescribeAssetGroupRequest
	GetPageNo() *int32
	SetPageSize(v int32) *DescribeAssetGroupRequest
	GetPageSize() *int32
	SetRegion(v string) *DescribeAssetGroupRequest
	GetRegion() *string
	SetRegionId(v string) *DescribeAssetGroupRequest
	GetRegionId() *string
	SetType(v string) *DescribeAssetGroupRequest
	GetType() *string
}

type DescribeAssetGroupRequest struct {
	// The name of the asset group. For WAF, this parameter specifies the WAF instance ID.
	//
	// example:
	//
	// waf_v2_public_cn-lbj382l****
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries to return on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of the asset instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The region ID of the Anti-DDoS Origin instance.
	//
	// > You can call [DescribeRegions](https://help.aliyun.com/document_detail/118703.html) to query all region IDs supported by Anti-DDoS Origin.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The type of the asset group. Valid values:
	//
	// - **waf**: WAF assets.
	//
	// - **ga**: Global Accelerator (GA) assets.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeAssetGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAssetGroupRequest) GoString() string {
	return s.String()
}

func (s *DescribeAssetGroupRequest) GetName() *string {
	return s.Name
}

func (s *DescribeAssetGroupRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *DescribeAssetGroupRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAssetGroupRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeAssetGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAssetGroupRequest) GetType() *string {
	return s.Type
}

func (s *DescribeAssetGroupRequest) SetName(v string) *DescribeAssetGroupRequest {
	s.Name = &v
	return s
}

func (s *DescribeAssetGroupRequest) SetPageNo(v int32) *DescribeAssetGroupRequest {
	s.PageNo = &v
	return s
}

func (s *DescribeAssetGroupRequest) SetPageSize(v int32) *DescribeAssetGroupRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAssetGroupRequest) SetRegion(v string) *DescribeAssetGroupRequest {
	s.Region = &v
	return s
}

func (s *DescribeAssetGroupRequest) SetRegionId(v string) *DescribeAssetGroupRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAssetGroupRequest) SetType(v string) *DescribeAssetGroupRequest {
	s.Type = &v
	return s
}

func (s *DescribeAssetGroupRequest) Validate() error {
	return dara.Validate(s)
}
