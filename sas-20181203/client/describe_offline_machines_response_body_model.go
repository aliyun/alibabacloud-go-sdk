// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeOfflineMachinesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeOfflineMachinesResponseBody
	GetCurrentPage() *int32
	SetMachineList(v []*DescribeOfflineMachinesResponseBodyMachineList) *DescribeOfflineMachinesResponseBody
	GetMachineList() []*DescribeOfflineMachinesResponseBodyMachineList
	SetPageSize(v int32) *DescribeOfflineMachinesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeOfflineMachinesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeOfflineMachinesResponseBody
	GetTotalCount() *int32
}

type DescribeOfflineMachinesResponseBody struct {
	// The current page number displayed during a paged query. This parameter is used for paging.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The list of server information.
	MachineList []*DescribeOfflineMachinesResponseBodyMachineList `json:"MachineList,omitempty" xml:"MachineList,omitempty" type:"Repeated"`
	// The maximum number of entries displayed per page during a paged query. This parameter is used for paging.
	//
	// example:
	//
	// 5
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 7E0618A9-D5EF-4220-9471-C42B5E92719F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries returned.
	//
	// example:
	//
	// 44
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeOfflineMachinesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfflineMachinesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeOfflineMachinesResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeOfflineMachinesResponseBody) GetMachineList() []*DescribeOfflineMachinesResponseBodyMachineList {
	return s.MachineList
}

func (s *DescribeOfflineMachinesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeOfflineMachinesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeOfflineMachinesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeOfflineMachinesResponseBody) SetCurrentPage(v int32) *DescribeOfflineMachinesResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBody) SetMachineList(v []*DescribeOfflineMachinesResponseBodyMachineList) *DescribeOfflineMachinesResponseBody {
	s.MachineList = v
	return s
}

func (s *DescribeOfflineMachinesResponseBody) SetPageSize(v int32) *DescribeOfflineMachinesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBody) SetRequestId(v string) *DescribeOfflineMachinesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBody) SetTotalCount(v int32) *DescribeOfflineMachinesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBody) Validate() error {
	if s.MachineList != nil {
		for _, item := range s.MachineList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeOfflineMachinesResponseBodyMachineList struct {
	// The ID of the server instance.
	//
	// example:
	//
	// sas-bdrvxb4b****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the server instance.
	//
	// example:
	//
	// sql-test-001
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The public IP address of the server.
	//
	// example:
	//
	// 120.79.XX.XX
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address of the server.
	//
	// example:
	//
	// 192.168.XX.XX
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The region where the server resides.
	//
	// example:
	//
	// cn-hangzhou
	MachineRegion *string `json:"MachineRegion,omitempty" xml:"MachineRegion,omitempty"`
	// The operating system of the server. Valid values:
	//
	// - **linux**: Linux
	//
	// - **windows**: Windows
	//
	// - **windows-2003**: Windows 2003
	//
	// example:
	//
	// linux
	Os *string `json:"Os,omitempty" xml:"Os,omitempty"`
	// The ID of the region where the server resides.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UUID of the server.
	//
	// example:
	//
	// 6d5b361f-958d-48a8-a9d2-d6e82c1****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// The server vendor. Valid values:
	//
	// - **0**: Alibaba Cloud asset
	//
	// - **1**: Non-cloud asset
	//
	// - **2**: IDC asset
	//
	// - **3**, **4**, **5**, **7**: Other cloud asset
	//
	// - **8**: Lightweight asset
	//
	// example:
	//
	// 0
	Vendor *int32 `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
	// The name of the server service provider. Valid values:
	//
	// - **ALIYUN**: Alibaba Cloud
	//
	// - **OUT**: Non-Alibaba Cloud asset
	//
	// - **IDC**: IDC
	//
	// - **TENCENT**: Other cloud
	//
	// - **HUAWEICLOUD**: Other cloud
	//
	// - **Microsoft**: Other cloud
	//
	// - **AWS**: Other cloud
	//
	// - **TRIPARTITE**: Simple application server
	//
	// example:
	//
	// ALIYUN
	VendorName *string `json:"VendorName,omitempty" xml:"VendorName,omitempty"`
}

func (s DescribeOfflineMachinesResponseBodyMachineList) String() string {
	return dara.Prettify(s)
}

func (s DescribeOfflineMachinesResponseBodyMachineList) GoString() string {
	return s.String()
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetInternetIp() *string {
	return s.InternetIp
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetMachineRegion() *string {
	return s.MachineRegion
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetOs() *string {
	return s.Os
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetVendor() *int32 {
	return s.Vendor
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) GetVendorName() *string {
	return s.VendorName
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetInstanceId(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.InstanceId = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetInstanceName(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.InstanceName = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetInternetIp(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.InternetIp = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetIntranetIp(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.IntranetIp = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetMachineRegion(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.MachineRegion = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetOs(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.Os = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetRegionId(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.RegionId = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetUuid(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.Uuid = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetVendor(v int32) *DescribeOfflineMachinesResponseBodyMachineList {
	s.Vendor = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) SetVendorName(v string) *DescribeOfflineMachinesResponseBodyMachineList {
	s.VendorName = &v
	return s
}

func (s *DescribeOfflineMachinesResponseBodyMachineList) Validate() error {
	return dara.Validate(s)
}
