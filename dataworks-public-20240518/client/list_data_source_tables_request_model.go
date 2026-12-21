// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataSourceTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v int64) *ListDataSourceTablesRequest
	GetDataSourceId() *int64
	SetDatabase(v string) *ListDataSourceTablesRequest
	GetDatabase() *string
	SetPageNumber(v int64) *ListDataSourceTablesRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListDataSourceTablesRequest
	GetPageSize() *int64
	SetProjectId(v int64) *ListDataSourceTablesRequest
	GetProjectId() *int64
	SetResourceGroupId(v string) *ListDataSourceTablesRequest
	GetResourceGroupId() *string
	SetSchema(v string) *ListDataSourceTablesRequest
	GetSchema() *string
	SetTable(v string) *ListDataSourceTablesRequest
	GetTable() *string
}

type ListDataSourceTablesRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// 144544
	DataSourceId *int64 `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// example:
	//
	// test_db_1
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 1000011
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// Serverless_res_group_524257424564736_6831777003****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// example:
	//
	// test_schema_1
	Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
	// example:
	//
	// test_table_1
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s ListDataSourceTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourceTablesRequest) GoString() string {
	return s.String()
}

func (s *ListDataSourceTablesRequest) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *ListDataSourceTablesRequest) GetDatabase() *string {
	return s.Database
}

func (s *ListDataSourceTablesRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDataSourceTablesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDataSourceTablesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListDataSourceTablesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListDataSourceTablesRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListDataSourceTablesRequest) GetTable() *string {
	return s.Table
}

func (s *ListDataSourceTablesRequest) SetDataSourceId(v int64) *ListDataSourceTablesRequest {
	s.DataSourceId = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetDatabase(v string) *ListDataSourceTablesRequest {
	s.Database = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetPageNumber(v int64) *ListDataSourceTablesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetPageSize(v int64) *ListDataSourceTablesRequest {
	s.PageSize = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetProjectId(v int64) *ListDataSourceTablesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetResourceGroupId(v string) *ListDataSourceTablesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetSchema(v string) *ListDataSourceTablesRequest {
	s.Schema = &v
	return s
}

func (s *ListDataSourceTablesRequest) SetTable(v string) *ListDataSourceTablesRequest {
	s.Table = &v
	return s
}

func (s *ListDataSourceTablesRequest) Validate() error {
	return dara.Validate(s)
}
