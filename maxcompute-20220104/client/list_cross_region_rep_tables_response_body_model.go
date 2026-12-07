// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossRegionRepTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCrossRegionRepTablesResponseBodyData) *ListCrossRegionRepTablesResponseBody
	GetData() *ListCrossRegionRepTablesResponseBodyData
	SetErrorCode(v string) *ListCrossRegionRepTablesResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListCrossRegionRepTablesResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListCrossRegionRepTablesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListCrossRegionRepTablesResponseBody
	GetRequestId() *string
}

type ListCrossRegionRepTablesResponseBody struct {
	// The query result, which includes the table replication details on the current page. If matching replication tasks are found, pagination information is also returned.
	Data *ListCrossRegionRepTablesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails. For example, if the page number is less than 1, ILLEGAL_ARGUMENT is returned.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// pageNumber should be bigger than 0
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request. A value of 200 indicates that the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can provide this value for troubleshooting.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListCrossRegionRepTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionRepTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListCrossRegionRepTablesResponseBody) GetData() *ListCrossRegionRepTablesResponseBodyData {
	return s.Data
}

func (s *ListCrossRegionRepTablesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCrossRegionRepTablesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListCrossRegionRepTablesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListCrossRegionRepTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossRegionRepTablesResponseBody) SetData(v *ListCrossRegionRepTablesResponseBodyData) *ListCrossRegionRepTablesResponseBody {
	s.Data = v
	return s
}

func (s *ListCrossRegionRepTablesResponseBody) SetErrorCode(v string) *ListCrossRegionRepTablesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBody) SetErrorMsg(v string) *ListCrossRegionRepTablesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBody) SetHttpCode(v int32) *ListCrossRegionRepTablesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBody) SetRequestId(v string) *ListCrossRegionRepTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCrossRegionRepTablesResponseBodyData struct {
	// The list of table replication details on the current page. If no matching replication tasks are found or no matching tables exist on the current page, an empty list is returned.
	CrossRegionRepTables []*ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables `json:"crossRegionRepTables,omitempty" xml:"crossRegionRepTables,omitempty" type:"Repeated"`
	// The page number used for the current query.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The actual maximum number of entries per page used for the current query.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of internal tables that match the query conditions. Only tables that have a cluster storage path are counted.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListCrossRegionRepTablesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionRepTablesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCrossRegionRepTablesResponseBodyData) GetCrossRegionRepTables() []*ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	return s.CrossRegionRepTables
}

func (s *ListCrossRegionRepTablesResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListCrossRegionRepTablesResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListCrossRegionRepTablesResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListCrossRegionRepTablesResponseBodyData) SetCrossRegionRepTables(v []*ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) *ListCrossRegionRepTablesResponseBodyData {
	s.CrossRegionRepTables = v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyData) SetPageNumber(v int64) *ListCrossRegionRepTablesResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyData) SetPageSize(v int64) *ListCrossRegionRepTablesResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyData) SetTotalCount(v int64) *ListCrossRegionRepTablesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyData) Validate() error {
	if s.CrossRegionRepTables != nil {
		for _, item := range s.CrossRegionRepTables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables struct {
	// The data version time in the backup region. For partitioned tables with partition statistics, the backup version time of the same partition mentioned above is used. The format is yyyy-MM-dd HH:mm:ss, and the time zone is UTC+8.
	//
	// example:
	//
	// 2026-12-03 16:19:30
	BackupDataVersionTime *string `json:"backupDataVersionTime,omitempty" xml:"backupDataVersionTime,omitempty"`
	// The number of partitions with identical primary and secondary data versions among the partitions involved in the statistics. This field applies to partitioned tables.
	//
	// example:
	//
	// 11
	ConsistentPartitionCnt *int32 `json:"consistentPartitionCnt,omitempty" xml:"consistentPartitionCnt,omitempty"`
	// The difference between the data version time in the primary region and the corresponding backup version time, in milliseconds.
	//
	// example:
	//
	// 30000
	Delay *int64 `json:"delay,omitempty" xml:"delay,omitempty"`
	// Indicates whether the primary and secondary data versions are consistent. For non-partitioned tables, the primary and secondary versions of the table are compared. For partitioned tables, true is returned only when partition statistics are obtained and all partitions involved in the statistics are consistent.
	IsConsistent *bool `json:"isConsistent,omitempty" xml:"isConsistent,omitempty"`
	// Indicates whether the table is a partitioned table. Valid values:
	//
	// - true: The table is a partitioned table.
	//
	// - false: The table is a non-partitioned table.
	IsPartitioned *bool `json:"isPartitioned,omitempty" xml:"isPartitioned,omitempty"`
	// The number of partitions involved in consistency statistics. Only partitions whose data versions can be read on both the primary and secondary sides are counted. This field applies to partitioned tables.
	//
	// example:
	//
	// 12
	PartitionCnt *int32 `json:"partitionCnt,omitempty" xml:"partitionCnt,omitempty"`
	// The data version time in the primary region. For partitioned tables with partition statistics, the latest primary region version time among the partitions involved in the statistics is used. The format is yyyy-MM-dd HH:mm:ss, and the time zone is UTC+8.
	//
	// example:
	//
	// 2026-12-03 16:20:00
	PrimaryDataVersionTime *string `json:"primaryDataVersionTime,omitempty" xml:"primaryDataVersionTime,omitempty"`
	// The name of the MaxCompute project that serves as the replication source.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The table ID. This field is not returned in the current API implementation.
	//
	// example:
	//
	// tableId-xxx
	TableId *string `json:"tableId,omitempty" xml:"tableId,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// sales_detail
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GoString() string {
	return s.String()
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetBackupDataVersionTime() *string {
	return s.BackupDataVersionTime
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetConsistentPartitionCnt() *int32 {
	return s.ConsistentPartitionCnt
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetDelay() *int64 {
	return s.Delay
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetIsConsistent() *bool {
	return s.IsConsistent
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetIsPartitioned() *bool {
	return s.IsPartitioned
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetPartitionCnt() *int32 {
	return s.PartitionCnt
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetPrimaryDataVersionTime() *string {
	return s.PrimaryDataVersionTime
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetTableId() *string {
	return s.TableId
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) GetTableName() *string {
	return s.TableName
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetBackupDataVersionTime(v string) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.BackupDataVersionTime = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetConsistentPartitionCnt(v int32) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.ConsistentPartitionCnt = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetDelay(v int64) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.Delay = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetIsConsistent(v bool) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.IsConsistent = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetIsPartitioned(v bool) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.IsPartitioned = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetPartitionCnt(v int32) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.PartitionCnt = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetPrimaryDataVersionTime(v string) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.PrimaryDataVersionTime = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetProjectName(v string) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.ProjectName = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetSchemaName(v string) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.SchemaName = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetTableId(v string) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.TableId = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) SetTableName(v string) *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables {
	s.TableName = &v
	return s
}

func (s *ListCrossRegionRepTablesResponseBodyDataCrossRegionRepTables) Validate() error {
	return dara.Validate(s)
}
