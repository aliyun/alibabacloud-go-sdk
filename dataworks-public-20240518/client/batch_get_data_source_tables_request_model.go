// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetDataSourceTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v int64) *BatchGetDataSourceTablesRequest
	GetDataSourceId() *int64
	SetProjectId(v int64) *BatchGetDataSourceTablesRequest
	GetProjectId() *int64
	SetResourceGroupId(v string) *BatchGetDataSourceTablesRequest
	GetResourceGroupId() *string
	SetTables(v []*BatchGetDataSourceTablesRequestTables) *BatchGetDataSourceTablesRequest
	GetTables() []*BatchGetDataSourceTablesRequestTables
}

type BatchGetDataSourceTablesRequest struct {
	// The ID of the data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// 144544
	DataSourceId *int64 `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The ID of the DataWorks workspace. You can click the wrench icon in the upper-right corner of the page to go to the workspace management page and view the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10001
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The unique identifier of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// Serverless_res_group_123456789012345_9876543210****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The table query conditions. Some data source types such as MySQL, Hologres, and MaxCompute support batch queries, with a maximum of 100 tables per batch. Some data source types support only single-table queries.
	Tables []*BatchGetDataSourceTablesRequestTables `json:"Tables,omitempty" xml:"Tables,omitempty" type:"Repeated"`
}

func (s BatchGetDataSourceTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesRequest) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesRequest) GetDataSourceId() *int64 {
	return s.DataSourceId
}

func (s *BatchGetDataSourceTablesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *BatchGetDataSourceTablesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *BatchGetDataSourceTablesRequest) GetTables() []*BatchGetDataSourceTablesRequestTables {
	return s.Tables
}

func (s *BatchGetDataSourceTablesRequest) SetDataSourceId(v int64) *BatchGetDataSourceTablesRequest {
	s.DataSourceId = &v
	return s
}

func (s *BatchGetDataSourceTablesRequest) SetProjectId(v int64) *BatchGetDataSourceTablesRequest {
	s.ProjectId = &v
	return s
}

func (s *BatchGetDataSourceTablesRequest) SetResourceGroupId(v string) *BatchGetDataSourceTablesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *BatchGetDataSourceTablesRequest) SetTables(v []*BatchGetDataSourceTablesRequestTables) *BatchGetDataSourceTablesRequest {
	s.Tables = v
	return s
}

func (s *BatchGetDataSourceTablesRequest) Validate() error {
	if s.Tables != nil {
		for _, item := range s.Tables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchGetDataSourceTablesRequestTables struct {
	// The name of the database. Exact match.
	//
	// example:
	//
	// test_db_1
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The name of the schema. Exact match.
	//
	// example:
	//
	// test_schema_1
	Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
	// The name of the table. Exact match.
	//
	// example:
	//
	// test_table_1
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s BatchGetDataSourceTablesRequestTables) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesRequestTables) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesRequestTables) GetDatabase() *string {
	return s.Database
}

func (s *BatchGetDataSourceTablesRequestTables) GetSchema() *string {
	return s.Schema
}

func (s *BatchGetDataSourceTablesRequestTables) GetTable() *string {
	return s.Table
}

func (s *BatchGetDataSourceTablesRequestTables) SetDatabase(v string) *BatchGetDataSourceTablesRequestTables {
	s.Database = &v
	return s
}

func (s *BatchGetDataSourceTablesRequestTables) SetSchema(v string) *BatchGetDataSourceTablesRequestTables {
	s.Schema = &v
	return s
}

func (s *BatchGetDataSourceTablesRequestTables) SetTable(v string) *BatchGetDataSourceTablesRequestTables {
	s.Table = &v
	return s
}

func (s *BatchGetDataSourceTablesRequestTables) Validate() error {
	return dara.Validate(s)
}
