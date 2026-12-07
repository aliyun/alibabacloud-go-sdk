// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int64) *ListDisasterRecoveryTablesRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListDisasterRecoveryTablesRequest
	GetPageSize() *int64
	SetRegion(v string) *ListDisasterRecoveryTablesRequest
	GetRegion() *string
	SetSchemaName(v string) *ListDisasterRecoveryTablesRequest
	GetSchemaName() *string
	SetTableName(v string) *ListDisasterRecoveryTablesRequest
	GetTableName() *string
}

type ListDisasterRecoveryTablesRequest struct {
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
	// The region ID. If you do not specify this parameter, the region of the current request is used by default.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The schema name for exact filtering. If this parameter is omitted or left empty, tables are not filtered by schema.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The table name for exact filtering. If this parameter is omitted or left empty, tables are not filtered by table name.
	//
	// example:
	//
	// sales_detail
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s ListDisasterRecoveryTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryTablesRequest) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryTablesRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDisasterRecoveryTablesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDisasterRecoveryTablesRequest) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveryTablesRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListDisasterRecoveryTablesRequest) GetTableName() *string {
	return s.TableName
}

func (s *ListDisasterRecoveryTablesRequest) SetPageNumber(v int64) *ListDisasterRecoveryTablesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDisasterRecoveryTablesRequest) SetPageSize(v int64) *ListDisasterRecoveryTablesRequest {
	s.PageSize = &v
	return s
}

func (s *ListDisasterRecoveryTablesRequest) SetRegion(v string) *ListDisasterRecoveryTablesRequest {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveryTablesRequest) SetSchemaName(v string) *ListDisasterRecoveryTablesRequest {
	s.SchemaName = &v
	return s
}

func (s *ListDisasterRecoveryTablesRequest) SetTableName(v string) *ListDisasterRecoveryTablesRequest {
	s.TableName = &v
	return s
}

func (s *ListDisasterRecoveryTablesRequest) Validate() error {
	return dara.Validate(s)
}
