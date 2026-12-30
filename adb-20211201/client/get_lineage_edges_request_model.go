// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageEdgesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *GetLineageEdgesRequest
	GetDBClusterId() *string
	SetDirection(v string) *GetLineageEdgesRequest
	GetDirection() *string
	SetObjectName(v string) *GetLineageEdgesRequest
	GetObjectName() *string
	SetRecentSeconds(v int64) *GetLineageEdgesRequest
	GetRecentSeconds() *int64
	SetRegionId(v string) *GetLineageEdgesRequest
	GetRegionId() *string
}

type GetLineageEdgesRequest struct {
	// The ID of the AnalyticDB for MySQL Data Lakehouse Edition cluster for which you want to query lineage information.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1d8lbdj22rx****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The query direction. Default value: BOTH. This value queries both direct upstream and downstream relationships.
	//
	// example:
	//
	// BOTH
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The canonical physical identifier of the lineage object. You can call the GetLineageObjectName operation to obtain this identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE.adb.123456
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The time range in seconds within which lineage events occurred. The value must be a positive integer, including the start time. If this parameter is not specified, all recorded direct relationships are queried.
	//
	// example:
	//
	// 604800
	RecentSeconds *int64 `json:"RecentSeconds,omitempty" xml:"RecentSeconds,omitempty"`
	// The ID of the region where the target cluster is deployed. You can call the DescribeRegions operation to query supported regions.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetLineageEdgesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEdgesRequest) GoString() string {
	return s.String()
}

func (s *GetLineageEdgesRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *GetLineageEdgesRequest) GetDirection() *string {
	return s.Direction
}

func (s *GetLineageEdgesRequest) GetObjectName() *string {
	return s.ObjectName
}

func (s *GetLineageEdgesRequest) GetRecentSeconds() *int64 {
	return s.RecentSeconds
}

func (s *GetLineageEdgesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetLineageEdgesRequest) SetDBClusterId(v string) *GetLineageEdgesRequest {
	s.DBClusterId = &v
	return s
}

func (s *GetLineageEdgesRequest) SetDirection(v string) *GetLineageEdgesRequest {
	s.Direction = &v
	return s
}

func (s *GetLineageEdgesRequest) SetObjectName(v string) *GetLineageEdgesRequest {
	s.ObjectName = &v
	return s
}

func (s *GetLineageEdgesRequest) SetRecentSeconds(v int64) *GetLineageEdgesRequest {
	s.RecentSeconds = &v
	return s
}

func (s *GetLineageEdgesRequest) SetRegionId(v string) *GetLineageEdgesRequest {
	s.RegionId = &v
	return s
}

func (s *GetLineageEdgesRequest) Validate() error {
	return dara.Validate(s)
}
