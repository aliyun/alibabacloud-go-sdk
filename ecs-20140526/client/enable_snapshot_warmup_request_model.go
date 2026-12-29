// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSnapshotWarmupRequest interface {
  dara.Model
  String() string
  GoString() string
  SetClientToken(v string) *EnableSnapshotWarmupRequest
  GetClientToken() *string 
  SetMaxConcurrencyCreateDiskCount(v int32) *EnableSnapshotWarmupRequest
  GetMaxConcurrencyCreateDiskCount() *int32 
  SetRegionId(v string) *EnableSnapshotWarmupRequest
  GetRegionId() *string 
  SetResourceOwnerId(v int64) *EnableSnapshotWarmupRequest
  GetResourceOwnerId() *int64 
  SetRetentionHours(v int32) *EnableSnapshotWarmupRequest
  GetRetentionHours() *int32 
  SetSnapshotId(v string) *EnableSnapshotWarmupRequest
  GetSnapshotId() *string 
  SetZoneId(v string) *EnableSnapshotWarmupRequest
  GetZoneId() *string 
}

type EnableSnapshotWarmupRequest struct {
  // The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must make sure that it is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see [How to ensure idempotence](https://www.alibabacloud.com/help/en/ecs/developer-reference/how-to-ensure-idempotence).
  // 
  // example:
  // 
  // 5EC38E7D-389F-1925-ABE2-D7925A8F****
  ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
  // The maximum number of disks with lossless performance that can be concurrently created from a prefetched snapshot at a time.
  // 
  // Disks created within the specified limit have lossless data loading performance. Disks created beyond this limit do not benefit from the performance improvements provided by prefetching.
  // 
  // Valid values: 100 to 10000. The value must be a multiple of 100.
  // 
  // Default value: 100.
  // 
  // > This quota is automatically restored after it is consumed.
  // 
  // example:
  // 
  // 100
  MaxConcurrencyCreateDiskCount *int32 `json:"MaxConcurrencyCreateDiskCount,omitempty" xml:"MaxConcurrencyCreateDiskCount,omitempty"`
  // The region ID. You can call the [DescribeRegions](https://www.alibabacloud.com/help/en/ecs/developer-reference/api-ecs-2014-05-26-describeregions) operation to query the most recent region list.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // cn-hangzhou
  RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
  ResourceOwnerId *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
  // The validity period of snapshot prefetching. Unit: hours. The value cannot exceed the retention period of the snapshot.
  // 
  // Default value: 1.
  // 
  // example:
  // 
  // 3
  RetentionHours *int32 `json:"RetentionHours,omitempty" xml:"RetentionHours,omitempty"`
  // The snapshot ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // s-bp67acfmxazb4p****
  SnapshotId *string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty"`
  // The zone ID.
  // 
  // This parameter is required.
  // 
  // if can be null:
  // true
  // 
  // example:
  // 
  // cn-hangzhou-h
  ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s EnableSnapshotWarmupRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableSnapshotWarmupRequest) GoString() string {
  return s.String()
}

func (s *EnableSnapshotWarmupRequest) GetClientToken() *string  {
  return s.ClientToken
}

func (s *EnableSnapshotWarmupRequest) GetMaxConcurrencyCreateDiskCount() *int32  {
  return s.MaxConcurrencyCreateDiskCount
}

func (s *EnableSnapshotWarmupRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *EnableSnapshotWarmupRequest) GetResourceOwnerId() *int64  {
  return s.ResourceOwnerId
}

func (s *EnableSnapshotWarmupRequest) GetRetentionHours() *int32  {
  return s.RetentionHours
}

func (s *EnableSnapshotWarmupRequest) GetSnapshotId() *string  {
  return s.SnapshotId
}

func (s *EnableSnapshotWarmupRequest) GetZoneId() *string  {
  return s.ZoneId
}

func (s *EnableSnapshotWarmupRequest) SetClientToken(v string) *EnableSnapshotWarmupRequest {
  s.ClientToken = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) SetMaxConcurrencyCreateDiskCount(v int32) *EnableSnapshotWarmupRequest {
  s.MaxConcurrencyCreateDiskCount = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) SetRegionId(v string) *EnableSnapshotWarmupRequest {
  s.RegionId = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) SetResourceOwnerId(v int64) *EnableSnapshotWarmupRequest {
  s.ResourceOwnerId = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) SetRetentionHours(v int32) *EnableSnapshotWarmupRequest {
  s.RetentionHours = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) SetSnapshotId(v string) *EnableSnapshotWarmupRequest {
  s.SnapshotId = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) SetZoneId(v string) *EnableSnapshotWarmupRequest {
  s.ZoneId = &v
  return s
}

func (s *EnableSnapshotWarmupRequest) Validate() error {
  return dara.Validate(s)
}

