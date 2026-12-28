// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSnapshotWarmupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeSnapshotWarmupsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSnapshotWarmupsRequest
	GetNextToken() *string
	SetRegionId(v string) *DescribeSnapshotWarmupsRequest
	GetRegionId() *string
	SetResourceOwnerId(v int64) *DescribeSnapshotWarmupsRequest
	GetResourceOwnerId() *int64
	SetSnapshotId(v []*string) *DescribeSnapshotWarmupsRequest
	GetSnapshotId() []*string
	SetStatus(v string) *DescribeSnapshotWarmupsRequest
	GetStatus() *string
	SetZoneId(v []*string) *DescribeSnapshotWarmupsRequest
	GetZoneId() []*string
}

type DescribeSnapshotWarmupsRequest struct {
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId        *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerId *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// example:
	//
	// s-bp67acfmxazb4p****
	SnapshotId []*string `json:"SnapshotId,omitempty" xml:"SnapshotId,omitempty" type:"Repeated"`
	// example:
	//
	// Enabled
	Status *string   `json:"Status,omitempty" xml:"Status,omitempty"`
	ZoneId []*string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty" type:"Repeated"`
}

func (s DescribeSnapshotWarmupsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSnapshotWarmupsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSnapshotWarmupsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSnapshotWarmupsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSnapshotWarmupsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSnapshotWarmupsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeSnapshotWarmupsRequest) GetSnapshotId() []*string {
	return s.SnapshotId
}

func (s *DescribeSnapshotWarmupsRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeSnapshotWarmupsRequest) GetZoneId() []*string {
	return s.ZoneId
}

func (s *DescribeSnapshotWarmupsRequest) SetMaxResults(v int32) *DescribeSnapshotWarmupsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) SetNextToken(v string) *DescribeSnapshotWarmupsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) SetRegionId(v string) *DescribeSnapshotWarmupsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) SetResourceOwnerId(v int64) *DescribeSnapshotWarmupsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) SetSnapshotId(v []*string) *DescribeSnapshotWarmupsRequest {
	s.SnapshotId = v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) SetStatus(v string) *DescribeSnapshotWarmupsRequest {
	s.Status = &v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) SetZoneId(v []*string) *DescribeSnapshotWarmupsRequest {
	s.ZoneId = v
	return s
}

func (s *DescribeSnapshotWarmupsRequest) Validate() error {
	return dara.Validate(s)
}
