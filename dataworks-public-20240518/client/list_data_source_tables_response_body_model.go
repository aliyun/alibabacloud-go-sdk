// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataSourceTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListDataSourceTablesResponseBodyPagingInfo) *ListDataSourceTablesResponseBody
	GetPagingInfo() *ListDataSourceTablesResponseBodyPagingInfo
	SetRequestId(v string) *ListDataSourceTablesResponseBody
	GetRequestId() *string
}

type ListDataSourceTablesResponseBody struct {
	// The pagination information.
	PagingInfo *ListDataSourceTablesResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 0000-ABCD-EFG****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDataSourceTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourceTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataSourceTablesResponseBody) GetPagingInfo() *ListDataSourceTablesResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListDataSourceTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataSourceTablesResponseBody) SetPagingInfo(v *ListDataSourceTablesResponseBodyPagingInfo) *ListDataSourceTablesResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListDataSourceTablesResponseBody) SetRequestId(v string) *ListDataSourceTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataSourceTablesResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataSourceTablesResponseBodyPagingInfo struct {
	// The list of tables in the data source.
	DataSourceTables []*ListDataSourceTablesResponseBodyPagingInfoDataSourceTables `json:"DataSourceTables,omitempty" xml:"DataSourceTables,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries. Some data source types do not return the total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDataSourceTablesResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourceTablesResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) GetDataSourceTables() []*ListDataSourceTablesResponseBodyPagingInfoDataSourceTables {
	return s.DataSourceTables
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) SetDataSourceTables(v []*ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) *ListDataSourceTablesResponseBodyPagingInfo {
	s.DataSourceTables = v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) SetPageNumber(v int64) *ListDataSourceTablesResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) SetPageSize(v int64) *ListDataSourceTablesResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) SetTotalCount(v int64) *ListDataSourceTablesResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfo) Validate() error {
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

type ListDataSourceTablesResponseBodyPagingInfoDataSourceTables struct {
	// The database name.
	//
	// example:
	//
	// test_database_1
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The schema name.
	//
	// example:
	//
	// test_schema_1
	Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
	// The table name.
	//
	// example:
	//
	// test_table_1
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) String() string {
	return dara.Prettify(s)
}

func (s ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) GoString() string {
	return s.String()
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) GetDatabase() *string {
	return s.Database
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) GetSchema() *string {
	return s.Schema
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) GetTable() *string {
	return s.Table
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) SetDatabase(v string) *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables {
	s.Database = &v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) SetSchema(v string) *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables {
	s.Schema = &v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) SetTable(v string) *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables {
	s.Table = &v
	return s
}

func (s *ListDataSourceTablesResponseBodyPagingInfoDataSourceTables) Validate() error {
	return dara.Validate(s)
}
