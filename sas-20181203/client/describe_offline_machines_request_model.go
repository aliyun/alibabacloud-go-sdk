// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOfflineMachinesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeOfflineMachinesRequest
	GetCurrentPage() *int32
	SetOs(v string) *DescribeOfflineMachinesRequest
	GetOs() *string
	SetPageSize(v int32) *DescribeOfflineMachinesRequest
	GetPageSize() *int32
	SetRegionIdStr(v string) *DescribeOfflineMachinesRequest
	GetRegionIdStr() *string
	SetRegionNo(v string) *DescribeOfflineMachinesRequest
	GetRegionNo() *string
	SetRemark(v string) *DescribeOfflineMachinesRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribeOfflineMachinesRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeOfflineMachinesRequest
	GetSourceIp() *string
	SetVendor(v int32) *DescribeOfflineMachinesRequest
	GetVendor() *int32
}

type DescribeOfflineMachinesRequest struct {
	// Specifies the page number from which to start displaying the query results. Default value: **1**, which indicates that the results are displayed starting from the first page.
	//
	// example:
	//
	// 4
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The operating system.
	//
	// > You can call the [DescribeCriteria](~~DescribeCriteria~~) operation and obtain the supported operating systems from the **Values*	- of the item whose **Name*	- is **osType**.
	//
	// example:
	//
	// linux
	Os *string `json:"Os,omitempty" xml:"Os,omitempty"`
	// Specifies the number of backup files to display on each page in a paged query. Default value: **5**, which indicates that 5 backup files are displayed on each page.
	//
	// example:
	//
	// 5
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region where the server is located.
	//
	// > You can call the [DescribeCriteria](~~DescribeCriteria~~) operation and obtain the supported regions from the **Values*	- of the item whose **Name*	- is **regionId**.
	//
	// example:
	//
	// cn-hangzhou
	RegionIdStr *string `json:"RegionIdStr,omitempty" xml:"RegionIdStr,omitempty"`
	// The region where the server is located.
	//
	// > You can call the [DescribeCriteria](~~DescribeCriteria~~) operation and obtain the supported regions from the **Values*	- of the item whose **Name*	- is **regionId**.
	//
	// example:
	//
	// cn-hangzhou
	RegionNo *string `json:"RegionNo,omitempty" xml:"RegionNo,omitempty"`
	// The asset information to query. You can set this parameter to the asset name or public IP address.
	//
	// example:
	//
	// 172.20.XX.XX
	Remark                     *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 180.113.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The server vendor. Valid values:
	//
	// - **0**: Alibaba Cloud asset
	//
	// - **1**: asset outside Alibaba Cloud
	//
	// - **2**: IDC asset
	//
	// - **3**, **4**, **5**, and **7**: assets on other clouds
	//
	// - **8**: lightweight asset
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s DescribeOfflineMachinesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfflineMachinesRequest) GoString() string {
	return s.String()
}

func (s *DescribeOfflineMachinesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeOfflineMachinesRequest) GetOs() *string {
	return s.Os
}

func (s *DescribeOfflineMachinesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeOfflineMachinesRequest) GetRegionIdStr() *string {
	return s.RegionIdStr
}

func (s *DescribeOfflineMachinesRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *DescribeOfflineMachinesRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeOfflineMachinesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeOfflineMachinesRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeOfflineMachinesRequest) GetVendor() *int32 {
	return s.Vendor
}

func (s *DescribeOfflineMachinesRequest) SetCurrentPage(v int32) *DescribeOfflineMachinesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetOs(v string) *DescribeOfflineMachinesRequest {
	s.Os = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetPageSize(v int32) *DescribeOfflineMachinesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetRegionIdStr(v string) *DescribeOfflineMachinesRequest {
	s.RegionIdStr = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetRegionNo(v string) *DescribeOfflineMachinesRequest {
	s.RegionNo = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetRemark(v string) *DescribeOfflineMachinesRequest {
	s.Remark = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetResourceDirectoryAccountId(v int64) *DescribeOfflineMachinesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetSourceIp(v string) *DescribeOfflineMachinesRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) SetVendor(v int32) *DescribeOfflineMachinesRequest {
	s.Vendor = &v
	return s
}

func (s *DescribeOfflineMachinesRequest) Validate() error {
	return dara.Validate(s)
}
