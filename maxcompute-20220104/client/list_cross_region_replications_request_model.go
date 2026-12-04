// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossRegionReplicationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupRegion(v string) *ListCrossRegionReplicationsRequest
	GetBackupRegion() *string
	SetMarker(v int64) *ListCrossRegionReplicationsRequest
	GetMarker() *int64
	SetMaxItem(v int64) *ListCrossRegionReplicationsRequest
	GetMaxItem() *int64
	SetPageNumber(v int64) *ListCrossRegionReplicationsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListCrossRegionReplicationsRequest
	GetPageSize() *int64
	SetProjectName(v string) *ListCrossRegionReplicationsRequest
	GetProjectName() *string
	SetTenantId(v string) *ListCrossRegionReplicationsRequest
	GetTenantId() *string
}

type ListCrossRegionReplicationsRequest struct {
	// The ID of the backup region. If this parameter is omitted or left empty, the query scope includes all backup regions that meet the other conditions.
	//
	// example:
	//
	// cn-hangzhou
	BackupRegion *string `json:"backupRegion,omitempty" xml:"backupRegion,omitempty"`
	// A legacy compatibility parameter. You can omit this parameter. Passing a value for this parameter does not change the query start point. Use pageNumber to specify the page number.
	//
	// example:
	//
	// 0
	Marker *int64 `json:"marker,omitempty" xml:"marker,omitempty"`
	// A legacy compatibility parameter. You can omit this parameter. Passing a value for this parameter does not change the number of entries per page. Use pageSize to specify the number of entries per page.
	//
	// example:
	//
	// 10
	MaxItem *int64 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The maximum number of tasks to return per page. Default value: 10. The value must be greater than 0. If the value exceeds 50, it is processed as 50.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The name of the source MaxCompute project. The name is matched exactly. If this parameter is omitted or left empty, the query scope includes all projects that meet the other conditions.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The tenant ID, which is used to filter the replication tasks of the tenant. If this parameter is omitted or left empty, the tenant ID corresponding to the current request identity is used.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListCrossRegionReplicationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionReplicationsRequest) GoString() string {
	return s.String()
}

func (s *ListCrossRegionReplicationsRequest) GetBackupRegion() *string {
	return s.BackupRegion
}

func (s *ListCrossRegionReplicationsRequest) GetMarker() *int64 {
	return s.Marker
}

func (s *ListCrossRegionReplicationsRequest) GetMaxItem() *int64 {
	return s.MaxItem
}

func (s *ListCrossRegionReplicationsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListCrossRegionReplicationsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListCrossRegionReplicationsRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListCrossRegionReplicationsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListCrossRegionReplicationsRequest) SetBackupRegion(v string) *ListCrossRegionReplicationsRequest {
	s.BackupRegion = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) SetMarker(v int64) *ListCrossRegionReplicationsRequest {
	s.Marker = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) SetMaxItem(v int64) *ListCrossRegionReplicationsRequest {
	s.MaxItem = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) SetPageNumber(v int64) *ListCrossRegionReplicationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) SetPageSize(v int64) *ListCrossRegionReplicationsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) SetProjectName(v string) *ListCrossRegionReplicationsRequest {
	s.ProjectName = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) SetTenantId(v string) *ListCrossRegionReplicationsRequest {
	s.TenantId = &v
	return s
}

func (s *ListCrossRegionReplicationsRequest) Validate() error {
	return dara.Validate(s)
}
