// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSnapshotWarmupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeSnapshotWarmupsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSnapshotWarmupsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *DescribeSnapshotWarmupsResponseBody
	GetRequestId() *string
	SetSnapshotWarmups(v []*DescribeSnapshotWarmupsResponseBodySnapshotWarmups) *DescribeSnapshotWarmupsResponseBody
	GetSnapshotWarmups() []*DescribeSnapshotWarmupsResponseBodySnapshotWarmups
}

type DescribeSnapshotWarmupsResponseBody struct {
	// The maximum number of entries per page in a paging query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. Set the value to the `NextToken` value returned from the previous API call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The snapshot prefetch information.
	SnapshotWarmups []*DescribeSnapshotWarmupsResponseBodySnapshotWarmups `json:"SnapshotWarmups,omitempty" xml:"SnapshotWarmups,omitempty" type:"Repeated"`
}

func (s DescribeSnapshotWarmupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSnapshotWarmupsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSnapshotWarmupsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSnapshotWarmupsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSnapshotWarmupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSnapshotWarmupsResponseBody) GetSnapshotWarmups() []*DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	return s.SnapshotWarmups
}

func (s *DescribeSnapshotWarmupsResponseBody) SetMaxResults(v int32) *DescribeSnapshotWarmupsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBody) SetNextToken(v string) *DescribeSnapshotWarmupsResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBody) SetRequestId(v string) *DescribeSnapshotWarmupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBody) SetSnapshotWarmups(v []*DescribeSnapshotWarmupsResponseBodySnapshotWarmups) *DescribeSnapshotWarmupsResponseBody {
	s.SnapshotWarmups = v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBody) Validate() error {
	if s.SnapshotWarmups != nil {
		for _, item := range s.SnapshotWarmups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSnapshotWarmupsResponseBodySnapshotWarmups struct {
	// The number of performance-preserved disks that can be concurrently created from the prefetched snapshot in a single operation.
	//
	// example:
	//
	// 200
	AvailablePerformancePreservedCount *int32 `json:"AvailablePerformancePreservedCount,omitempty" xml:"AvailablePerformancePreservedCount,omitempty"`
	// The time when the prefetch disabling was completed. The time is displayed in the yyyy-MM-ddTHH:mm:ssZ format in accordance with the [ISO 8601](https://www.alibabacloud.com/help/en/ecs/developer-reference/iso-8601-time-format) standard. The time is in UTC.
	//
	// example:
	//
	// 2026-06-20T10:01:00Z
	DisabledTime *string `json:"DisabledTime,omitempty" xml:"DisabledTime,omitempty"`
	// The time when the prefetch disabling started. The time is displayed in the yyyy-MM-ddTHH:mm:ssZ format in accordance with the [ISO 8601](https://www.alibabacloud.com/help/en/ecs/developer-reference/iso-8601-time-format) standard. The time is in UTC.
	//
	// example:
	//
	// 2026-06-20T10:00:00Z
	DisablingTime *string `json:"DisablingTime,omitempty" xml:"DisablingTime,omitempty"`
	// The time when the prefetch was completed. The time is displayed in the yyyy-MM-ddTHH:mm:ssZ format in accordance with the [ISO 8601](https://www.alibabacloud.com/help/en/ecs/developer-reference/iso-8601-time-format) standard. The time is in UTC.
	//
	// example:
	//
	// 2026-06-20T08:01:00Z
	EnabledTime *string `json:"EnabledTime,omitempty" xml:"EnabledTime,omitempty"`
	// The time when the prefetch was enabled. The time is displayed in the yyyy-MM-ddTHH:mm:ssZ format in accordance with the [ISO 8601](https://www.alibabacloud.com/help/en/ecs/developer-reference/iso-8601-time-format) standard. The time is in UTC.
	//
	// example:
	//
	// 2026-06-20T08:00:00Z
	EnablingTime *string `json:"EnablingTime,omitempty" xml:"EnablingTime,omitempty"`
	// The maximum number of performance-preserved disks that can be concurrently created from the prefetched snapshot in a single operation.
	//
	// example:
	//
	// 200
	MaxConcurrencyCreateDiskCount *int32 `json:"MaxConcurrencyCreateDiskCount,omitempty" xml:"MaxConcurrencyCreateDiskCount,omitempty"`
	// The retention period of the snapshot prefetch.
	//
	// example:
	//
	// 2
	RetentionHours *int32 `json:"RetentionHours,omitempty" xml:"RetentionHours,omitempty"`
	// The ID of the snapshot.
	//
	// example:
	//
	// s-bp15ed6xe1yxeycg7****
	SnapshotId *string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty"`
	// The prefetch status.
	//
	// example:
	//
	// Enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the zone.
	//
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeSnapshotWarmupsResponseBodySnapshotWarmups) String() string {
	return dara.Prettify(s)
}

func (s DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GoString() string {
	return s.String()
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetAvailablePerformancePreservedCount() *int32 {
	return s.AvailablePerformancePreservedCount
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetDisabledTime() *string {
	return s.DisabledTime
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetDisablingTime() *string {
	return s.DisablingTime
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetEnabledTime() *string {
	return s.EnabledTime
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetEnablingTime() *string {
	return s.EnablingTime
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetMaxConcurrencyCreateDiskCount() *int32 {
	return s.MaxConcurrencyCreateDiskCount
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetRetentionHours() *int32 {
	return s.RetentionHours
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetStatus() *string {
	return s.Status
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetAvailablePerformancePreservedCount(v int32) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.AvailablePerformancePreservedCount = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetDisabledTime(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.DisabledTime = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetDisablingTime(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.DisablingTime = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetEnabledTime(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.EnabledTime = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetEnablingTime(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.EnablingTime = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetMaxConcurrencyCreateDiskCount(v int32) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.MaxConcurrencyCreateDiskCount = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetRetentionHours(v int32) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.RetentionHours = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetSnapshotId(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.SnapshotId = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetStatus(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.Status = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) SetZoneId(v string) *DescribeSnapshotWarmupsResponseBodySnapshotWarmups {
	s.ZoneId = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponseBodySnapshotWarmups) Validate() error {
	return dara.Validate(s)
}
