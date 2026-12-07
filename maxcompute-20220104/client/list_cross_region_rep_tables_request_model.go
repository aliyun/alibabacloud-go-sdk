// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossRegionRepTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupRegion(v string) *ListCrossRegionRepTablesRequest
	GetBackupRegion() *string
	SetPageNumber(v int64) *ListCrossRegionRepTablesRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListCrossRegionRepTablesRequest
	GetPageSize() *int64
	SetSchemaName(v string) *ListCrossRegionRepTablesRequest
	GetSchemaName() *string
	SetTableName(v string) *ListCrossRegionRepTablesRequest
	GetTableName() *string
	SetTenantId(v string) *ListCrossRegionRepTablesRequest
	GetTenantId() *string
}

type ListCrossRegionRepTablesRequest struct {
	// The ID of the backup region for the replication task. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shenzhen
	BackupRegion *string `json:"backupRegion,omitempty" xml:"backupRegion,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The maximum number of tables to return per page. Default value: 10. The value must be greater than 0. If the value exceeds 50, it is processed as 50.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The name of the schema to which the table belongs. The match is performed based on the full name. If this parameter is omitted or an empty string is passed, tables are not filtered by schema.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The name of the table. The match is performed based on the full name. If this parameter is omitted or an empty string is passed, tables are not filtered by table name.
	//
	// example:
	//
	// sales_detail
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
	// The ID of the tenant to which the replication task belongs. If this parameter is omitted or an empty string is passed, the tenant ID corresponding to the current request identity is used.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListCrossRegionRepTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionRepTablesRequest) GoString() string {
	return s.String()
}

func (s *ListCrossRegionRepTablesRequest) GetBackupRegion() *string {
	return s.BackupRegion
}

func (s *ListCrossRegionRepTablesRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListCrossRegionRepTablesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListCrossRegionRepTablesRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListCrossRegionRepTablesRequest) GetTableName() *string {
	return s.TableName
}

func (s *ListCrossRegionRepTablesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListCrossRegionRepTablesRequest) SetBackupRegion(v string) *ListCrossRegionRepTablesRequest {
	s.BackupRegion = &v
	return s
}

func (s *ListCrossRegionRepTablesRequest) SetPageNumber(v int64) *ListCrossRegionRepTablesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCrossRegionRepTablesRequest) SetPageSize(v int64) *ListCrossRegionRepTablesRequest {
	s.PageSize = &v
	return s
}

func (s *ListCrossRegionRepTablesRequest) SetSchemaName(v string) *ListCrossRegionRepTablesRequest {
	s.SchemaName = &v
	return s
}

func (s *ListCrossRegionRepTablesRequest) SetTableName(v string) *ListCrossRegionRepTablesRequest {
	s.TableName = &v
	return s
}

func (s *ListCrossRegionRepTablesRequest) SetTenantId(v string) *ListCrossRegionRepTablesRequest {
	s.TenantId = &v
	return s
}

func (s *ListCrossRegionRepTablesRequest) Validate() error {
	return dara.Validate(s)
}
