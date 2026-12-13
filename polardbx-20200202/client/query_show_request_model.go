// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryShowRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *QueryShowRequest
	GetDBInstanceId() *string
	SetDatabaseName(v string) *QueryShowRequest
	GetDatabaseName() *string
	SetFull(v bool) *QueryShowRequest
	GetFull() *bool
	SetKey(v string) *QueryShowRequest
	GetKey() *string
	SetPageNumber(v int32) *QueryShowRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *QueryShowRequest
	GetPageSize() *int32
	SetRegionId(v string) *QueryShowRequest
	GetRegionId() *string
	SetTableName(v string) *QueryShowRequest
	GetTableName() *string
	SetVariableName(v string) *QueryShowRequest
	GetVariableName() *string
}

type QueryShowRequest struct {
	// The ID of the PolarDB-X instance to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// pxc-bp1xxxxxxxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The database name. This parameter is required when Key is set to CREATE_DATABASE, CREATE_TABLE, TABLES, BROADCASTS, TABLEGROUP, TOPOLOGY, TABLE_INFO, TRANS, COLUMNAR_TRANS, METADATA_LOCK, DDL, DDL_RESULT, DDL_STATUS, or SEQUENCES. The name must be 1 to 64 characters in length and can contain letters, digits, underscores, and hyphens.
	//
	// example:
	//
	// sales
	DatabaseName *string `json:"DatabaseName,omitempty" xml:"DatabaseName,omitempty"`
	// Specifies whether to request extended results. Default value: `false`. For example, when querying `PROCESSLIST`, you can pass `true` to obtain the complete SQL text. This option requires support from the target kernel.
	//
	// example:
	//
	// false
	Full *bool `json:"Full,omitempty" xml:"Full,omitempty"`
	// The query type. For the required conditions of the database name and table name, see the parameter descriptions of DatabaseName and TableName. For the SQL statements corresponding to each query type, see the QueryShow operation description.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLES
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of rows to return per page. Valid values: 1 to 100. Default value: 20. When using Alibaba Cloud CLI to automatically obtain all paginated results, pass `--pager path=Data TotalCount=TotalNumber`.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The table name. When Key is set to CREATE_TABLE, TOPOLOGY, TABLE_INFO, or METADATA_LOCK, both TableName and DatabaseName are required. Pass the original table name, which must be 1 to 64 characters in length.
	//
	// example:
	//
	// orders
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The global variable name, used only for `VARIABLES`. Pass the complete variable name of 1 to 64 characters for exact match. If omitted, all global variables are queried.
	//
	// example:
	//
	// max_connections
	VariableName *string `json:"VariableName,omitempty" xml:"VariableName,omitempty"`
}

func (s QueryShowRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryShowRequest) GoString() string {
	return s.String()
}

func (s *QueryShowRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *QueryShowRequest) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *QueryShowRequest) GetFull() *bool {
	return s.Full
}

func (s *QueryShowRequest) GetKey() *string {
	return s.Key
}

func (s *QueryShowRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *QueryShowRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryShowRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *QueryShowRequest) GetTableName() *string {
	return s.TableName
}

func (s *QueryShowRequest) GetVariableName() *string {
	return s.VariableName
}

func (s *QueryShowRequest) SetDBInstanceId(v string) *QueryShowRequest {
	s.DBInstanceId = &v
	return s
}

func (s *QueryShowRequest) SetDatabaseName(v string) *QueryShowRequest {
	s.DatabaseName = &v
	return s
}

func (s *QueryShowRequest) SetFull(v bool) *QueryShowRequest {
	s.Full = &v
	return s
}

func (s *QueryShowRequest) SetKey(v string) *QueryShowRequest {
	s.Key = &v
	return s
}

func (s *QueryShowRequest) SetPageNumber(v int32) *QueryShowRequest {
	s.PageNumber = &v
	return s
}

func (s *QueryShowRequest) SetPageSize(v int32) *QueryShowRequest {
	s.PageSize = &v
	return s
}

func (s *QueryShowRequest) SetRegionId(v string) *QueryShowRequest {
	s.RegionId = &v
	return s
}

func (s *QueryShowRequest) SetTableName(v string) *QueryShowRequest {
	s.TableName = &v
	return s
}

func (s *QueryShowRequest) SetVariableName(v string) *QueryShowRequest {
	s.VariableName = &v
	return s
}

func (s *QueryShowRequest) Validate() error {
	return dara.Validate(s)
}
