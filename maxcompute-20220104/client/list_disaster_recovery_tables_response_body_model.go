// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryTablesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListDisasterRecoveryTablesResponseBodyData) *ListDisasterRecoveryTablesResponseBody
	GetData() *ListDisasterRecoveryTablesResponseBodyData
	SetErrorCode(v string) *ListDisasterRecoveryTablesResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListDisasterRecoveryTablesResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListDisasterRecoveryTablesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListDisasterRecoveryTablesResponseBody
	GetRequestId() *string
}

type ListDisasterRecoveryTablesResponseBody struct {
	// The query results of zone-disaster recovery tables in the project.
	Data *ListDisasterRecoveryTablesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is empty if the query is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the query is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListDisasterRecoveryTablesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryTablesResponseBody) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryTablesResponseBody) GetData() *ListDisasterRecoveryTablesResponseBodyData {
	return s.Data
}

func (s *ListDisasterRecoveryTablesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListDisasterRecoveryTablesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListDisasterRecoveryTablesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListDisasterRecoveryTablesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDisasterRecoveryTablesResponseBody) SetData(v *ListDisasterRecoveryTablesResponseBodyData) *ListDisasterRecoveryTablesResponseBody {
	s.Data = v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBody) SetErrorCode(v string) *ListDisasterRecoveryTablesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBody) SetErrorMsg(v string) *ListDisasterRecoveryTablesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBody) SetHttpCode(v int32) *ListDisasterRecoveryTablesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBody) SetRequestId(v string) *ListDisasterRecoveryTablesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDisasterRecoveryTablesResponseBodyData struct {
	// The list of tables on the current page. If no records exist on the current page, the list is [] and the pagination fields are omitted in the response.
	//
	// example:
	//
	// []
	DisasterRecoveriesTables []*ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables `json:"disasterRecoveriesTables,omitempty" xml:"disasterRecoveriesTables,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The actual page size.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of tables that meet the filtering conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListDisasterRecoveryTablesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryTablesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryTablesResponseBodyData) GetDisasterRecoveriesTables() []*ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	return s.DisasterRecoveriesTables
}

func (s *ListDisasterRecoveryTablesResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDisasterRecoveryTablesResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDisasterRecoveryTablesResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListDisasterRecoveryTablesResponseBodyData) SetDisasterRecoveriesTables(v []*ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) *ListDisasterRecoveryTablesResponseBodyData {
	s.DisasterRecoveriesTables = v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyData) SetPageNumber(v int64) *ListDisasterRecoveryTablesResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyData) SetPageSize(v int64) *ListDisasterRecoveryTablesResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyData) SetTotalCount(v int64) *ListDisasterRecoveryTablesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyData) Validate() error {
	if s.DisasterRecoveriesTables != nil {
		for _, item := range s.DisasterRecoveriesTables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables struct {
	// The key is the zone ID, and the value is the disaster recovery coverage percentage of the table. For partitioned tables, this value is calculated based on the proportion of partitions included in the statistics that meet the disaster recovery storage conditions. For non-partitioned tables, the value is 0 or 100. The same percentage is returned for the same table across all configured zones.
	//
	// example:
	//
	// {"cn-hangzhou-h":75.0,"cn-hangzhou-i":75.0}
	AzStatus map[string]*float32 `json:"azStatus,omitempty" xml:"azStatus,omitempty"`
	// The logical data size of the table, in bytes. For partitioned tables, this value is the sum of the data sizes of the partitions included in the statistics.
	//
	// example:
	//
	// 1048576
	DataSize *int64 `json:"dataSize,omitempty" xml:"dataSize,omitempty"`
	// This field is not returned by the current API operation.
	//
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// Specifies whether the table is a partitioned table.
	//
	// example:
	//
	// true
	IsPartitioned *bool `json:"isPartitioned,omitempty" xml:"isPartitioned,omitempty"`
	// The last modification time, represented as a UNIX timestamp in milliseconds. For partitioned tables, this value is the most recent modification time among the partitions included in the statistics. If the time is missing, 0 is returned.
	//
	// example:
	//
	// 1735689600000
	LastModifiedTime *int64 `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	// The name of the project to which the table belongs.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// This field is not returned by the current API operation.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// sales_detail
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetAzStatus() map[string]*float32 {
	return s.AzStatus
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetDataSize() *int64 {
	return s.DataSize
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetId() *int64 {
	return s.Id
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetIsPartitioned() *bool {
	return s.IsPartitioned
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetLastModifiedTime() *int64 {
	return s.LastModifiedTime
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) GetTableName() *string {
	return s.TableName
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetAzStatus(v map[string]*float32) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.AzStatus = v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetDataSize(v int64) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.DataSize = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetId(v int64) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.Id = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetIsPartitioned(v bool) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.IsPartitioned = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetLastModifiedTime(v int64) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.LastModifiedTime = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetProjectName(v string) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.ProjectName = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetRegion(v string) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetSchemaName(v string) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.SchemaName = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) SetTableName(v string) *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables {
	s.TableName = &v
	return s
}

func (s *ListDisasterRecoveryTablesResponseBodyDataDisasterRecoveriesTables) Validate() error {
	return dara.Validate(s)
}
