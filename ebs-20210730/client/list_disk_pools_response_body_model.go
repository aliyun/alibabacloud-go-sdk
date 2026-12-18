// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiskPoolsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiskPools(v []*ListDiskPoolsResponseBodyDiskPools) *ListDiskPoolsResponseBody
	GetDiskPools() []*ListDiskPoolsResponseBodyDiskPools
	SetMaxResults(v int32) *ListDiskPoolsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListDiskPoolsResponseBody
	GetNextToken() *string
	SetPageNumber(v int32) *ListDiskPoolsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListDiskPoolsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListDiskPoolsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *ListDiskPoolsResponseBody
	GetTotalCount() *int64
}

type ListDiskPoolsResponseBody struct {
	// The list of DiskPool instances.
	//
	// example:
	//
	// []
	DiskPools []*ListDiskPoolsResponseBodyDiskPools `json:"DiskPools,omitempty" xml:"DiskPools,omitempty" type:"Repeated"`
	// The maximum number of results returned for the current request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. The value is the NextToken value returned by the previous API call.
	//
	// example:
	//
	// NextToken
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID. This ID is returned regardless of whether the API call is successful.
	//
	// example:
	//
	// AAA478A0-BEE6-1D42-BEB6-A9CFEAD6****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDiskPoolsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDiskPoolsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDiskPoolsResponseBody) GetDiskPools() []*ListDiskPoolsResponseBodyDiskPools {
	return s.DiskPools
}

func (s *ListDiskPoolsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDiskPoolsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDiskPoolsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDiskPoolsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDiskPoolsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDiskPoolsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListDiskPoolsResponseBody) SetDiskPools(v []*ListDiskPoolsResponseBodyDiskPools) *ListDiskPoolsResponseBody {
	s.DiskPools = v
	return s
}

func (s *ListDiskPoolsResponseBody) SetMaxResults(v int32) *ListDiskPoolsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDiskPoolsResponseBody) SetNextToken(v string) *ListDiskPoolsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDiskPoolsResponseBody) SetPageNumber(v int32) *ListDiskPoolsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListDiskPoolsResponseBody) SetPageSize(v int32) *ListDiskPoolsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListDiskPoolsResponseBody) SetRequestId(v string) *ListDiskPoolsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDiskPoolsResponseBody) SetTotalCount(v int64) *ListDiskPoolsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListDiskPoolsResponseBody) Validate() error {
	if s.DiskPools != nil {
		for _, item := range s.DiskPools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDiskPoolsResponseBodyDiskPools struct {
	// The Alibaba Cloud account ID.
	//
	// example:
	//
	// 1295858888******
	AliUid *string `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The automatic expansion policy.
	//
	// example:
	//
	// {}
	AutoResizePolicy *string `json:"AutoResizePolicy,omitempty" xml:"AutoResizePolicy,omitempty"`
	// The performance density, which is the throughput provisioned per GiB.
	//
	// example:
	//
	// 0.1
	BpsPerGb *float64 `json:"BpsPerGb,omitempty" xml:"BpsPerGb,omitempty"`
	// The capacity of the DiskPool in GiB.
	//
	// example:
	//
	// 10240
	CapacityGb *int64 `json:"CapacityGb,omitempty" xml:"CapacityGb,omitempty"`
	// The creation timestamp.
	//
	// example:
	//
	// 1797584227
	CreateAt *int64 `json:"CreateAt,omitempty" xml:"CreateAt,omitempty"`
	// The release timestamp.
	//
	// example:
	//
	// 1797584227
	DeleteAt *int64 `json:"DeleteAt,omitempty" xml:"DeleteAt,omitempty"`
	// The number of created cloud disks.
	//
	// example:
	//
	// 1
	DeviceCreatedCount *int64 `json:"DeviceCreatedCount,omitempty" xml:"DeviceCreatedCount,omitempty"`
	// The total capacity of the created cloud disks.
	//
	// example:
	//
	// 1024
	DeviceCreatedSizeGb *int64 `json:"DeviceCreatedSizeGb,omitempty" xml:"DeviceCreatedSizeGb,omitempty"`
	// Currently unused.
	//
	// example:
	//
	// 0
	DeviceUsedSizeBytes *int64 `json:"DeviceUsedSizeBytes,omitempty" xml:"DeviceUsedSizeBytes,omitempty"`
	// The cloud disk category. Valid values:
	//
	// cloud_agentic_disk: Agentic Disk.
	//
	// example:
	//
	// cloud_agentic_disk
	DiskCategory *string `json:"DiskCategory,omitempty" xml:"DiskCategory,omitempty"`
	// The ID of the DiskPool instance.
	//
	// example:
	//
	// dp-xxxx
	DiskPoolId *string `json:"DiskPoolId,omitempty" xml:"DiskPoolId,omitempty"`
	// The name of the DiskPool.
	//
	// example:
	//
	// test
	DiskPoolName *string `json:"DiskPoolName,omitempty" xml:"DiskPoolName,omitempty"`
	// Specifies whether to enable automatic capacity expansion. Default value: true.
	//
	// example:
	//
	// true
	EnableAutoExpand *bool `json:"EnableAutoExpand,omitempty" xml:"EnableAutoExpand,omitempty"`
	// Specifies whether to enable automatic scale-in for the cluster. Default value: false. This parameter cannot be modified.
	//
	// example:
	//
	// false
	EnableAutoShrink *bool `json:"EnableAutoShrink,omitempty" xml:"EnableAutoShrink,omitempty"`
	// The timestamp of the last expansion.
	//
	// example:
	//
	// 1797584227
	LastResizeAt *int64 `json:"LastResizeAt,omitempty" xml:"LastResizeAt,omitempty"`
	// The modification timestamp.
	//
	// example:
	//
	// 1797584227
	ModifyAt *int64 `json:"ModifyAt,omitempty" xml:"ModifyAt,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The status of the DiskPool.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The DiskPool type. Valid values:
	//
	// Standard: Basic. Default value: Standard.
	//
	// example:
	//
	// Standard
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The timestamp of the type change.
	//
	// example:
	//
	// 1797584227
	TypeChangedAt *int64 `json:"TypeChangedAt,omitempty" xml:"TypeChangedAt,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-shanghai-f
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s ListDiskPoolsResponseBodyDiskPools) String() string {
	return dara.Prettify(s)
}

func (s ListDiskPoolsResponseBodyDiskPools) GoString() string {
	return s.String()
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetAliUid() *string {
	return s.AliUid
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetAutoResizePolicy() *string {
	return s.AutoResizePolicy
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetBpsPerGb() *float64 {
	return s.BpsPerGb
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetCapacityGb() *int64 {
	return s.CapacityGb
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetCreateAt() *int64 {
	return s.CreateAt
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDeleteAt() *int64 {
	return s.DeleteAt
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDeviceCreatedCount() *int64 {
	return s.DeviceCreatedCount
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDeviceCreatedSizeGb() *int64 {
	return s.DeviceCreatedSizeGb
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDeviceUsedSizeBytes() *int64 {
	return s.DeviceUsedSizeBytes
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDiskCategory() *string {
	return s.DiskCategory
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDiskPoolId() *string {
	return s.DiskPoolId
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetDiskPoolName() *string {
	return s.DiskPoolName
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetEnableAutoExpand() *bool {
	return s.EnableAutoExpand
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetEnableAutoShrink() *bool {
	return s.EnableAutoShrink
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetLastResizeAt() *int64 {
	return s.LastResizeAt
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetModifyAt() *int64 {
	return s.ModifyAt
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetStatus() *string {
	return s.Status
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetType() *string {
	return s.Type
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetTypeChangedAt() *int64 {
	return s.TypeChangedAt
}

func (s *ListDiskPoolsResponseBodyDiskPools) GetZoneId() *string {
	return s.ZoneId
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetAliUid(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.AliUid = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetAutoResizePolicy(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.AutoResizePolicy = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetBpsPerGb(v float64) *ListDiskPoolsResponseBodyDiskPools {
	s.BpsPerGb = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetCapacityGb(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.CapacityGb = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetCreateAt(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.CreateAt = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDeleteAt(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.DeleteAt = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDeviceCreatedCount(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.DeviceCreatedCount = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDeviceCreatedSizeGb(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.DeviceCreatedSizeGb = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDeviceUsedSizeBytes(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.DeviceUsedSizeBytes = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDiskCategory(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.DiskCategory = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDiskPoolId(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.DiskPoolId = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetDiskPoolName(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.DiskPoolName = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetEnableAutoExpand(v bool) *ListDiskPoolsResponseBodyDiskPools {
	s.EnableAutoExpand = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetEnableAutoShrink(v bool) *ListDiskPoolsResponseBodyDiskPools {
	s.EnableAutoShrink = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetLastResizeAt(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.LastResizeAt = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetModifyAt(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.ModifyAt = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetRegionId(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.RegionId = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetStatus(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.Status = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetType(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.Type = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetTypeChangedAt(v int64) *ListDiskPoolsResponseBodyDiskPools {
	s.TypeChangedAt = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) SetZoneId(v string) *ListDiskPoolsResponseBodyDiskPools {
	s.ZoneId = &v
	return s
}

func (s *ListDiskPoolsResponseBodyDiskPools) Validate() error {
	return dara.Validate(s)
}
