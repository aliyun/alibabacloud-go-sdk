// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryPartitionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListDisasterRecoveryPartitionsResponseBodyData) *ListDisasterRecoveryPartitionsResponseBody
	GetData() *ListDisasterRecoveryPartitionsResponseBodyData
	SetErrorCode(v string) *ListDisasterRecoveryPartitionsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListDisasterRecoveryPartitionsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListDisasterRecoveryPartitionsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListDisasterRecoveryPartitionsResponseBody
	GetRequestId() *string
}

type ListDisasterRecoveryPartitionsResponseBody struct {
	// The query results of zone-disaster recovery partitions for the project and table.
	Data *ListDisasterRecoveryPartitionsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The status code in the response body. This parameter is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListDisasterRecoveryPartitionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryPartitionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryPartitionsResponseBody) GetData() *ListDisasterRecoveryPartitionsResponseBodyData {
	return s.Data
}

func (s *ListDisasterRecoveryPartitionsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListDisasterRecoveryPartitionsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListDisasterRecoveryPartitionsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListDisasterRecoveryPartitionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDisasterRecoveryPartitionsResponseBody) SetData(v *ListDisasterRecoveryPartitionsResponseBodyData) *ListDisasterRecoveryPartitionsResponseBody {
	s.Data = v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBody) SetErrorCode(v string) *ListDisasterRecoveryPartitionsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBody) SetErrorMsg(v string) *ListDisasterRecoveryPartitionsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBody) SetHttpCode(v int32) *ListDisasterRecoveryPartitionsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBody) SetRequestId(v string) *ListDisasterRecoveryPartitionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDisasterRecoveryPartitionsResponseBodyData struct {
	// The list of partitions on the current page. If there are no records on the current page, the list is [] and the pagination fields are omitted in the response.
	//
	// example:
	//
	// []
	DisasterRecoveriesPartitions []*ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions `json:"disasterRecoveriesPartitions,omitempty" xml:"disasterRecoveriesPartitions,omitempty" type:"Repeated"`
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
	// The total number of partitions that meet the filtering conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListDisasterRecoveryPartitionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryPartitionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) GetDisasterRecoveriesPartitions() []*ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	return s.DisasterRecoveriesPartitions
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) SetDisasterRecoveriesPartitions(v []*ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) *ListDisasterRecoveryPartitionsResponseBodyData {
	s.DisasterRecoveriesPartitions = v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) SetPageNumber(v int64) *ListDisasterRecoveryPartitionsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) SetPageSize(v int64) *ListDisasterRecoveryPartitionsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) SetTotalCount(v int64) *ListDisasterRecoveryPartitionsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyData) Validate() error {
	if s.DisasterRecoveriesPartitions != nil {
		for _, item := range s.DisasterRecoveriesPartitions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions struct {
	// The key is the zone ID and the value is the disaster recovery readiness status of the partition. The same value is returned for the same partition across all configured zones. An empty object is returned if no zone is configured.
	//
	// example:
	//
	// {"cn-hangzhou-h":100.0,"cn-hangzhou-i":100.0}
	AzStatus map[string]*float32 `json:"azStatus,omitempty" xml:"azStatus,omitempty"`
	// The logical data size of the partition, in bytes.
	//
	// example:
	//
	// 1048576
	DataSize *int64 `json:"dataSize,omitempty" xml:"dataSize,omitempty"`
	// This parameter is not returned by the current API operation.
	//
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The last modified time of the partition, represented as a UNIX timestamp in milliseconds. 0 is returned if the modification time is unavailable.
	//
	// example:
	//
	// 1735689600000
	LastModifiedTime *int64 `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	// The name of the partition.
	//
	// example:
	//
	// ds=20250101
	PartitionName *string `json:"partitionName,omitempty" xml:"partitionName,omitempty"`
	// The name of the project to which the partition belongs.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// This parameter is not returned by the current API operation.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the schema to which the partition belongs.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The name of the table to which the partition belongs.
	//
	// example:
	//
	// sales_detail
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetAzStatus() map[string]*float32 {
	return s.AzStatus
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetDataSize() *int64 {
	return s.DataSize
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetId() *int64 {
	return s.Id
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetLastModifiedTime() *int64 {
	return s.LastModifiedTime
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetPartitionName() *string {
	return s.PartitionName
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) GetTableName() *string {
	return s.TableName
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetAzStatus(v map[string]*float32) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.AzStatus = v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetDataSize(v int64) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.DataSize = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetId(v int64) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.Id = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetLastModifiedTime(v int64) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.LastModifiedTime = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetPartitionName(v string) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.PartitionName = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetProjectName(v string) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.ProjectName = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetRegion(v string) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetSchemaName(v string) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.SchemaName = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) SetTableName(v string) *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions {
	s.TableName = &v
	return s
}

func (s *ListDisasterRecoveryPartitionsResponseBodyDataDisasterRecoveriesPartitions) Validate() error {
	return dara.Validate(s)
}
