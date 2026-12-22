// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetDataSourceTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceTables(v []*BatchGetDataSourceTablesResponseBodyDataSourceTables) *BatchGetDataSourceTablesResponseBody
	GetDataSourceTables() []*BatchGetDataSourceTablesResponseBodyDataSourceTables
	SetRequestId(v string) *BatchGetDataSourceTablesResponseBody
	GetRequestId() *string
}

type BatchGetDataSourceTablesResponseBody struct {
	// The list of tables in the data source.
	DataSourceTables []*BatchGetDataSourceTablesResponseBodyDataSourceTables `json:"DataSourceTables,omitempty" xml:"DataSourceTables,omitempty" type:"Repeated"`
	// The ID of the request. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// E6F0DBDD-5AD****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s BatchGetDataSourceTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesResponseBody) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesResponseBody) GetDataSourceTables() []*BatchGetDataSourceTablesResponseBodyDataSourceTables {
	return s.DataSourceTables
}

func (s *BatchGetDataSourceTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchGetDataSourceTablesResponseBody) SetDataSourceTables(v []*BatchGetDataSourceTablesResponseBodyDataSourceTables) *BatchGetDataSourceTablesResponseBody {
	s.DataSourceTables = v
	return s
}

func (s *BatchGetDataSourceTablesResponseBody) SetRequestId(v string) *BatchGetDataSourceTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBody) Validate() error {
	if s.DataSourceTables != nil {
		for _, item := range s.DataSourceTables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchGetDataSourceTablesResponseBodyDataSourceTables struct {
	// The column information.
	Columns []*BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The comment of the table.
	//
	// example:
	//
	// table for testing
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The name of the database.
	//
	// example:
	//
	// test_db_1
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// Indicates whether the table exists. Valid values:
	//
	// - true: The table exists.
	//
	// - false: The table does not exist.
	//
	// example:
	//
	// true
	Exist *string `json:"Exist,omitempty" xml:"Exist,omitempty"`
	// The properties of the table.
	Properties []*BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties `json:"Properties,omitempty" xml:"Properties,omitempty" type:"Repeated"`
	// The name of the schema.
	//
	// example:
	//
	// test_schema_1
	Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// test_table_1
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s BatchGetDataSourceTablesResponseBodyDataSourceTables) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesResponseBodyDataSourceTables) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetColumns() []*BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	return s.Columns
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetComment() *string {
	return s.Comment
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetDatabase() *string {
	return s.Database
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetExist() *string {
	return s.Exist
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetProperties() []*BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties {
	return s.Properties
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetSchema() *string {
	return s.Schema
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) GetTable() *string {
	return s.Table
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetColumns(v []*BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Columns = v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetComment(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Comment = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetDatabase(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Database = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetExist(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Exist = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetProperties(v []*BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Properties = v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetSchema(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Schema = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) SetTable(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTables {
	s.Table = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTables) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Properties != nil {
		for _, item := range s.Properties {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns struct {
	// The comment of the column.
	//
	// example:
	//
	// unique id
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The data type of the column.
	//
	// example:
	//
	// bigint
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// The name of the column.
	//
	// example:
	//
	// id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Indicates whether the column is nullable.
	//
	// example:
	//
	// false
	Nullable *bool `json:"Nullable,omitempty" xml:"Nullable,omitempty"`
	// Indicates whether the column is a partition key column. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// example:
	//
	// false
	PartitionKey *bool `json:"PartitionKey,omitempty" xml:"PartitionKey,omitempty"`
	// Indicates whether the column is a primary key column. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// example:
	//
	// true
	PrimaryKey *bool `json:"PrimaryKey,omitempty" xml:"PrimaryKey,omitempty"`
}

func (s BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GetComment() *string {
	return s.Comment
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GetDataType() *string {
	return s.DataType
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GetName() *string {
	return s.Name
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GetNullable() *bool {
	return s.Nullable
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GetPartitionKey() *bool {
	return s.PartitionKey
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) GetPrimaryKey() *bool {
	return s.PrimaryKey
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) SetComment(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	s.Comment = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) SetDataType(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	s.DataType = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) SetName(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	s.Name = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) SetNullable(v bool) *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	s.Nullable = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) SetPartitionKey(v bool) *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	s.PartitionKey = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) SetPrimaryKey(v bool) *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns {
	s.PrimaryKey = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesColumns) Validate() error {
	return dara.Validate(s)
}

type BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties struct {
	// The name of the property.
	//
	// example:
	//
	// key1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the property.
	//
	// example:
	//
	// value1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) GetKey() *string {
	return s.Key
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) GetValue() *string {
	return s.Value
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) SetKey(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties {
	s.Key = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) SetValue(v string) *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties {
	s.Value = &v
	return s
}

func (s *BatchGetDataSourceTablesResponseBodyDataSourceTablesProperties) Validate() error {
	return dara.Validate(s)
}
