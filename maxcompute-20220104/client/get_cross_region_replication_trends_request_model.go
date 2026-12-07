// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossRegionReplicationTrendsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupRegion(v string) *GetCrossRegionReplicationTrendsRequest
	GetBackupRegion() *string
	SetEndDate(v string) *GetCrossRegionReplicationTrendsRequest
	GetEndDate() *string
	SetStartDate(v string) *GetCrossRegionReplicationTrendsRequest
	GetStartDate() *string
	SetTenantId(v string) *GetCrossRegionReplicationTrendsRequest
	GetTenantId() *string
}

type GetCrossRegionReplicationTrendsRequest struct {
	// The ID of the backup region for the replication task. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BackupRegion *string `json:"backupRegion,omitempty" xml:"backupRegion,omitempty"`
	// The end date of the query. This parameter is required. The format is yyyy-MM-dd. The value must be a valid date. If the end date is the same as the start date, the trend records for that day are queried.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-03
	EndDate *string `json:"endDate,omitempty" xml:"endDate,omitempty"`
	// The start date of the query. This parameter is required. The format is yyyy-MM-dd. The value must be a valid date and cannot be later than the end date.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-01
	StartDate *string `json:"startDate,omitempty" xml:"startDate,omitempty"`
	// The ID of the tenant to which the replication task belongs. If this parameter is omitted or an empty string is passed, the tenant ID corresponding to the current request identity is used.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetCrossRegionReplicationTrendsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCrossRegionReplicationTrendsRequest) GoString() string {
	return s.String()
}

func (s *GetCrossRegionReplicationTrendsRequest) GetBackupRegion() *string {
	return s.BackupRegion
}

func (s *GetCrossRegionReplicationTrendsRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *GetCrossRegionReplicationTrendsRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *GetCrossRegionReplicationTrendsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetCrossRegionReplicationTrendsRequest) SetBackupRegion(v string) *GetCrossRegionReplicationTrendsRequest {
	s.BackupRegion = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsRequest) SetEndDate(v string) *GetCrossRegionReplicationTrendsRequest {
	s.EndDate = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsRequest) SetStartDate(v string) *GetCrossRegionReplicationTrendsRequest {
	s.StartDate = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsRequest) SetTenantId(v string) *GetCrossRegionReplicationTrendsRequest {
	s.TenantId = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsRequest) Validate() error {
	return dara.Validate(s)
}
