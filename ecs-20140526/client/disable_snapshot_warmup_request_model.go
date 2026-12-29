// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSnapshotWarmupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DisableSnapshotWarmupRequest
	GetClientToken() *string
	SetRegionId(v string) *DisableSnapshotWarmupRequest
	GetRegionId() *string
	SetResourceOwnerId(v int64) *DisableSnapshotWarmupRequest
	GetResourceOwnerId() *int64
	SetSnapshotId(v string) *DisableSnapshotWarmupRequest
	GetSnapshotId() *string
	SetZoneId(v string) *DisableSnapshotWarmupRequest
	GetZoneId() *string
}

type DisableSnapshotWarmupRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can generate a parameter value on your client to ensure that the parameter value is unique across different requests. The ClientToken parameter can only contain ASCII characters and cannot exceed 64 characters in length. For more information, see [How to ensure idempotence](https://www.alibabacloud.com/help/en/ecs/developer-reference/how-to-ensure-idempotence).
	//
	// example:
	//
	// 5EC38E7D-389F-1925-ABE2-D7925A8F****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The region ID. You can call [DescribeRegions](https://www.alibabacloud.com/help/en/ecs/developer-reference/api-ecs-2014-05-26-describeregions) to query the most recent Alibaba Cloud region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId        *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerId *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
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
	// Default value: empty, which indicates that the snapshot prefetching capability is disabled in all zones.
	//
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DisableSnapshotWarmupRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableSnapshotWarmupRequest) GoString() string {
	return s.String()
}

func (s *DisableSnapshotWarmupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DisableSnapshotWarmupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DisableSnapshotWarmupRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DisableSnapshotWarmupRequest) GetSnapshotId() *string {
	return s.SnapshotId
}

func (s *DisableSnapshotWarmupRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DisableSnapshotWarmupRequest) SetClientToken(v string) *DisableSnapshotWarmupRequest {
	s.ClientToken = &v
	return s
}

func (s *DisableSnapshotWarmupRequest) SetRegionId(v string) *DisableSnapshotWarmupRequest {
	s.RegionId = &v
	return s
}

func (s *DisableSnapshotWarmupRequest) SetResourceOwnerId(v int64) *DisableSnapshotWarmupRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DisableSnapshotWarmupRequest) SetSnapshotId(v string) *DisableSnapshotWarmupRequest {
	s.SnapshotId = &v
	return s
}

func (s *DisableSnapshotWarmupRequest) SetZoneId(v string) *DisableSnapshotWarmupRequest {
	s.ZoneId = &v
	return s
}

func (s *DisableSnapshotWarmupRequest) Validate() error {
	return dara.Validate(s)
}
