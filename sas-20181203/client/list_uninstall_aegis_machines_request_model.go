// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUninstallAegisMachinesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListUninstallAegisMachinesRequest
	GetCurrentPage() *int32
	SetOs(v string) *ListUninstallAegisMachinesRequest
	GetOs() *string
	SetPageSize(v int32) *ListUninstallAegisMachinesRequest
	GetPageSize() *int32
	SetRegionIdStr(v string) *ListUninstallAegisMachinesRequest
	GetRegionIdStr() *string
	SetRegionNo(v string) *ListUninstallAegisMachinesRequest
	GetRegionNo() *string
	SetRemark(v string) *ListUninstallAegisMachinesRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ListUninstallAegisMachinesRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *ListUninstallAegisMachinesRequest
	GetSourceIp() *string
	SetVendor(v int32) *ListUninstallAegisMachinesRequest
	GetVendor() *int32
}

type ListUninstallAegisMachinesRequest struct {
	// The number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 4
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The operating system.
	//
	// > You can call the [DescribeCriteria](~~DescribeCriteria~~) operation and set **Name*	- to **osType*	- to query the supported operating systems from the **Values*	- field.
	//
	// example:
	//
	// linux
	Os *string `json:"Os,omitempty" xml:"Os,omitempty"`
	// The Settings for paging in a paged query specify the number of backup files to return on each page. Default value: **5**, which indicates that 5 backup files are displayed on each page.
	//
	// example:
	//
	// 5
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region where the server resides.
	//
	// > You can call the [DescribeCriteria](~~DescribeCriteria~~) operation and set **Name*	- to **regionId*	- to query the supported regions from the **Values*	- field.
	//
	// example:
	//
	// cn-hangzhou
	RegionIdStr *string `json:"RegionIdStr,omitempty" xml:"RegionIdStr,omitempty"`
	// The region where the server resides.
	//
	// > You can call the [DescribeCriteria](~~DescribeCriteria~~) operation and set **Name*	- to **regionId*	- to query the supported regions from the **Values*	- field.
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
	// The source IP address.
	//
	// example:
	//
	// 180.113.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The server vendor. Valid values:
	//
	// - **0**: Alibaba Cloud asset
	//
	// - **1**: non-Alibaba Cloud asset
	//
	// - **2**: IDC asset
	//
	// - **3**, **4**, **5**, and **7**: asset from another cloud provider
	//
	// - **8**: lightweight asset
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListUninstallAegisMachinesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUninstallAegisMachinesRequest) GoString() string {
	return s.String()
}

func (s *ListUninstallAegisMachinesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUninstallAegisMachinesRequest) GetOs() *string {
	return s.Os
}

func (s *ListUninstallAegisMachinesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUninstallAegisMachinesRequest) GetRegionIdStr() *string {
	return s.RegionIdStr
}

func (s *ListUninstallAegisMachinesRequest) GetRegionNo() *string {
	return s.RegionNo
}

func (s *ListUninstallAegisMachinesRequest) GetRemark() *string {
	return s.Remark
}

func (s *ListUninstallAegisMachinesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListUninstallAegisMachinesRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *ListUninstallAegisMachinesRequest) GetVendor() *int32 {
	return s.Vendor
}

func (s *ListUninstallAegisMachinesRequest) SetCurrentPage(v int32) *ListUninstallAegisMachinesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetOs(v string) *ListUninstallAegisMachinesRequest {
	s.Os = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetPageSize(v int32) *ListUninstallAegisMachinesRequest {
	s.PageSize = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetRegionIdStr(v string) *ListUninstallAegisMachinesRequest {
	s.RegionIdStr = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetRegionNo(v string) *ListUninstallAegisMachinesRequest {
	s.RegionNo = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetRemark(v string) *ListUninstallAegisMachinesRequest {
	s.Remark = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetResourceDirectoryAccountId(v int64) *ListUninstallAegisMachinesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetSourceIp(v string) *ListUninstallAegisMachinesRequest {
	s.SourceIp = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) SetVendor(v int32) *ListUninstallAegisMachinesRequest {
	s.Vendor = &v
	return s
}

func (s *ListUninstallAegisMachinesRequest) Validate() error {
	return dara.Validate(s)
}
