// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentlessAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListAgentlessAssetRequest
	GetCurrentPage() *int32
	SetDiskType(v string) *ListAgentlessAssetRequest
	GetDiskType() *string
	SetInstanceId(v string) *ListAgentlessAssetRequest
	GetInstanceId() *string
	SetInstanceIds(v []*string) *ListAgentlessAssetRequest
	GetInstanceIds() []*string
	SetInstanceName(v string) *ListAgentlessAssetRequest
	GetInstanceName() *string
	SetPageSize(v int32) *ListAgentlessAssetRequest
	GetPageSize() *int32
	SetPlatform(v string) *ListAgentlessAssetRequest
	GetPlatform() *string
	SetResourceDirectoryAccountId(v int64) *ListAgentlessAssetRequest
	GetResourceDirectoryAccountId() *int64
	SetScanRegionId(v string) *ListAgentlessAssetRequest
	GetScanRegionId() *string
	SetTargetType(v int32) *ListAgentlessAssetRequest
	GetTargetType() *int32
}

type ListAgentlessAssetRequest struct {
	// The page number of the current page for paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The cloud disk type. Valid values:
	//
	// - **system**: system cloud disk
	//
	// - **data**: data cloud disk
	//
	// example:
	//
	// data
	DiskType *string `json:"DiskType,omitempty" xml:"DiskType,omitempty"`
	// The ID of the asset instance.
	//
	// example:
	//
	// s-bp1g6wxdwps7s9dz****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The list of asset instance IDs to query.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The name of the asset instance.
	//
	// example:
	//
	// ca_cpm_******
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The maximum number of entries to return on each page for paging in a paged query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The operating system type.
	//
	// example:
	//
	// CentOS
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// The ID of the Alibaba Cloud account that belongs to the member accounts in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	ScanRegionId *string `json:"ScanRegionId,omitempty" xml:"ScanRegionId,omitempty"`
	// The object type to scan. Valid values:
	//
	// - **3**: user snapshot
	//
	// - **4**: custom image
	//
	// This parameter is required. If it is not provided, the service returns InvalidTargetTypeParam (HTTP 400).
	//
	// example:
	//
	// 1
	TargetType *int32 `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s ListAgentlessAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentlessAssetRequest) GoString() string {
	return s.String()
}

func (s *ListAgentlessAssetRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAgentlessAssetRequest) GetDiskType() *string {
	return s.DiskType
}

func (s *ListAgentlessAssetRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListAgentlessAssetRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *ListAgentlessAssetRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListAgentlessAssetRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAgentlessAssetRequest) GetPlatform() *string {
	return s.Platform
}

func (s *ListAgentlessAssetRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAgentlessAssetRequest) GetScanRegionId() *string {
	return s.ScanRegionId
}

func (s *ListAgentlessAssetRequest) GetTargetType() *int32 {
	return s.TargetType
}

func (s *ListAgentlessAssetRequest) SetCurrentPage(v int32) *ListAgentlessAssetRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetDiskType(v string) *ListAgentlessAssetRequest {
	s.DiskType = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetInstanceId(v string) *ListAgentlessAssetRequest {
	s.InstanceId = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetInstanceIds(v []*string) *ListAgentlessAssetRequest {
	s.InstanceIds = v
	return s
}

func (s *ListAgentlessAssetRequest) SetInstanceName(v string) *ListAgentlessAssetRequest {
	s.InstanceName = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetPageSize(v int32) *ListAgentlessAssetRequest {
	s.PageSize = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetPlatform(v string) *ListAgentlessAssetRequest {
	s.Platform = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetResourceDirectoryAccountId(v int64) *ListAgentlessAssetRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetScanRegionId(v string) *ListAgentlessAssetRequest {
	s.ScanRegionId = &v
	return s
}

func (s *ListAgentlessAssetRequest) SetTargetType(v int32) *ListAgentlessAssetRequest {
	s.TargetType = &v
	return s
}

func (s *ListAgentlessAssetRequest) Validate() error {
	return dara.Validate(s)
}
