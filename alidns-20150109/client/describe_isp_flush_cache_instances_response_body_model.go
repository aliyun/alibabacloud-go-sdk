// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIspFlushCacheInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIspFlushCacheInstances(v []*DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) *DescribeIspFlushCacheInstancesResponseBody
	GetIspFlushCacheInstances() []*DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances
	SetPageNumber(v int32) *DescribeIspFlushCacheInstancesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeIspFlushCacheInstancesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeIspFlushCacheInstancesResponseBody
	GetRequestId() *string
	SetTotalItems(v int32) *DescribeIspFlushCacheInstancesResponseBody
	GetTotalItems() *int32
	SetTotalPages(v int32) *DescribeIspFlushCacheInstancesResponseBody
	GetTotalPages() *int32
}

type DescribeIspFlushCacheInstancesResponseBody struct {
	// The ISP cache refresh instances that match the query conditions.
	IspFlushCacheInstances []*DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances `json:"IspFlushCacheInstances,omitempty" xml:"IspFlushCacheInstances,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 536E9CAD-DB30-4647-AC87-AA5CC38C5382
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that match the query conditions.
	//
	// example:
	//
	// 1
	TotalItems *int32 `json:"TotalItems,omitempty" xml:"TotalItems,omitempty"`
	// The total number of pages that match the query conditions.
	//
	// example:
	//
	// 1
	TotalPages *int32 `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s DescribeIspFlushCacheInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheInstancesResponseBody) GetIspFlushCacheInstances() []*DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	return s.IspFlushCacheInstances
}

func (s *DescribeIspFlushCacheInstancesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeIspFlushCacheInstancesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeIspFlushCacheInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeIspFlushCacheInstancesResponseBody) GetTotalItems() *int32 {
	return s.TotalItems
}

func (s *DescribeIspFlushCacheInstancesResponseBody) GetTotalPages() *int32 {
	return s.TotalPages
}

func (s *DescribeIspFlushCacheInstancesResponseBody) SetIspFlushCacheInstances(v []*DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) *DescribeIspFlushCacheInstancesResponseBody {
	s.IspFlushCacheInstances = v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBody) SetPageNumber(v int32) *DescribeIspFlushCacheInstancesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBody) SetPageSize(v int32) *DescribeIspFlushCacheInstancesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBody) SetRequestId(v string) *DescribeIspFlushCacheInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBody) SetTotalItems(v int32) *DescribeIspFlushCacheInstancesResponseBody {
	s.TotalItems = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBody) SetTotalPages(v int32) *DescribeIspFlushCacheInstancesResponseBody {
	s.TotalPages = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBody) Validate() error {
	if s.IspFlushCacheInstances != nil {
		for _, item := range s.IspFlushCacheInstances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances struct {
	// The time when the instance expires. The time is in UTC and follows the yyyy-MM-ddTHH:mmZ format.
	//
	// example:
	//
	// 2024-06-14T00:00Z
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The UNIX timestamp in milliseconds when the instance expires.
	//
	// example:
	//
	// 1718323200000
	ExpireTimestamp *int64 `json:"ExpireTimestamp,omitempty" xml:"ExpireTimestamp,omitempty"`
	// The ID of the cache refresh instance.
	//
	// example:
	//
	// instance-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the cache refresh instance.
	//
	// example:
	//
	// updated-name
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The ISP to which the instance belongs. Valid values: TELECOM.
	//
	// example:
	//
	// TELECOM
	Isp *string `json:"Isp,omitempty" xml:"Isp,omitempty"`
	// The cache refresh quota information for the instance.
	QuotaInfo *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo `json:"QuotaInfo,omitempty" xml:"QuotaInfo,omitempty" type:"Struct"`
	// The instance status. Valid values: NORMAL for normal, EXHAUSTED for quota exhausted, and EXPIRED for expired.
	//
	// example:
	//
	// NORMAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The version code of the plan associated with the instance.
	//
	// example:
	//
	// 1.0
	VersionCode *string `json:"VersionCode,omitempty" xml:"VersionCode,omitempty"`
}

func (s DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetExpireTimestamp() *int64 {
	return s.ExpireTimestamp
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetIsp() *string {
	return s.Isp
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetQuotaInfo() *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo {
	return s.QuotaInfo
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetStatus() *string {
	return s.Status
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) GetVersionCode() *string {
	return s.VersionCode
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetExpireTime(v string) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.ExpireTime = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetExpireTimestamp(v int64) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.ExpireTimestamp = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetInstanceId(v string) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.InstanceId = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetInstanceName(v string) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.InstanceName = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetIsp(v string) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.Isp = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetQuotaInfo(v *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.QuotaInfo = v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetStatus(v string) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.Status = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) SetVersionCode(v string) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances {
	s.VersionCode = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstances) Validate() error {
	if s.QuotaInfo != nil {
		if err := s.QuotaInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo struct {
	// The total cache refresh quota available to the instance.
	//
	// example:
	//
	// 0
	InstanceQuota *int32 `json:"InstanceQuota,omitempty" xml:"InstanceQuota,omitempty"`
	// The used cache refresh quota of the instance.
	//
	// example:
	//
	// 0
	InstanceQuotaUsed *int32 `json:"InstanceQuotaUsed,omitempty" xml:"InstanceQuotaUsed,omitempty"`
}

func (s DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) GetInstanceQuota() *int32 {
	return s.InstanceQuota
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) GetInstanceQuotaUsed() *int32 {
	return s.InstanceQuotaUsed
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) SetInstanceQuota(v int32) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo {
	s.InstanceQuota = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) SetInstanceQuotaUsed(v int32) *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo {
	s.InstanceQuotaUsed = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesResponseBodyIspFlushCacheInstancesQuotaInfo) Validate() error {
	return dara.Validate(s)
}
