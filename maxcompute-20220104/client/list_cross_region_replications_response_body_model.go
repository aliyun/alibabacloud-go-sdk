// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossRegionReplicationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCrossRegionReplicationsResponseBodyData) *ListCrossRegionReplicationsResponseBody
	GetData() *ListCrossRegionReplicationsResponseBodyData
	SetErrorCode(v string) *ListCrossRegionReplicationsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListCrossRegionReplicationsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListCrossRegionReplicationsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListCrossRegionReplicationsResponseBody
	GetRequestId() *string
}

type ListCrossRegionReplicationsResponseBody struct {
	// The paging query results, which include the list of replication tasks on the current page and the paging information.
	Data *ListCrossRegionReplicationsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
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

func (s ListCrossRegionReplicationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionReplicationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListCrossRegionReplicationsResponseBody) GetData() *ListCrossRegionReplicationsResponseBodyData {
	return s.Data
}

func (s *ListCrossRegionReplicationsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCrossRegionReplicationsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListCrossRegionReplicationsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListCrossRegionReplicationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossRegionReplicationsResponseBody) SetData(v *ListCrossRegionReplicationsResponseBodyData) *ListCrossRegionReplicationsResponseBody {
	s.Data = v
	return s
}

func (s *ListCrossRegionReplicationsResponseBody) SetErrorCode(v string) *ListCrossRegionReplicationsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBody) SetErrorMsg(v string) *ListCrossRegionReplicationsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBody) SetHttpCode(v int32) *ListCrossRegionReplicationsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBody) SetRequestId(v string) *ListCrossRegionReplicationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCrossRegionReplicationsResponseBodyData struct {
	// The list of cross-region replication tasks on the current page. An empty list is returned if no matching tasks are found on the current page.
	CrossRegionReplications []*ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications `json:"crossRegionReplications,omitempty" xml:"crossRegionReplications,omitempty" type:"Repeated"`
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
	// The total number of tasks that meet the filter conditions across all pages.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListCrossRegionReplicationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionReplicationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCrossRegionReplicationsResponseBodyData) GetCrossRegionReplications() []*ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	return s.CrossRegionReplications
}

func (s *ListCrossRegionReplicationsResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListCrossRegionReplicationsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListCrossRegionReplicationsResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListCrossRegionReplicationsResponseBodyData) SetCrossRegionReplications(v []*ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) *ListCrossRegionReplicationsResponseBodyData {
	s.CrossRegionReplications = v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyData) SetPageNumber(v int64) *ListCrossRegionReplicationsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyData) SetPageSize(v int64) *ListCrossRegionReplicationsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyData) SetTotalCount(v int64) *ListCrossRegionReplicationsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyData) Validate() error {
	if s.CrossRegionReplications != nil {
		for _, item := range s.CrossRegionReplications {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications struct {
	// The ID of the backup region for the replication task.
	//
	// example:
	//
	// cn-hangzhou
	BackupRegion *string `json:"backupRegion,omitempty" xml:"backupRegion,omitempty"`
	// The creation time of the replication task. The time is displayed in UTC+8 in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-12-01 09:30:00
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The ID of the cross-region replication task.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The time of the most recent backup security snapshot. The time is displayed in UTC+8 in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-12-03 16:20:00
	LastBackupTime *string `json:"lastBackupTime,omitempty" xml:"lastBackupTime,omitempty"`
	// The name of the MaxCompute project that serves as the replication source.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The ID of the region where the source project resides.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The cross-region replication transfer volume of the task on the current day.
	//
	// example:
	//
	// 131072
	RepFlowDataSize *int64 `json:"repFlowDataSize,omitempty" xml:"repFlowDataSize,omitempty"`
	// The amount of data replicated in the backup region.
	//
	// example:
	//
	// 524288
	ReplicatedDataSize *int64 `json:"replicatedDataSize,omitempty" xml:"replicatedDataSize,omitempty"`
	// The total amount of data in the source project.
	//
	// example:
	//
	// 1048576
	TotalDataSize *int64 `json:"totalDataSize,omitempty" xml:"totalDataSize,omitempty"`
	// The estimated cumulative cross-region replication traffic. Currently, this value is the amount of data replicated in the backup region.
	//
	// example:
	//
	// 524288
	TotalRepDataSize *int64 `json:"totalRepDataSize,omitempty" xml:"totalRepDataSize,omitempty"`
}

func (s ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) String() string {
	return dara.Prettify(s)
}

func (s ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GoString() string {
	return s.String()
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetBackupRegion() *string {
	return s.BackupRegion
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetId() *int64 {
	return s.Id
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetLastBackupTime() *string {
	return s.LastBackupTime
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetRegion() *string {
	return s.Region
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetRepFlowDataSize() *int64 {
	return s.RepFlowDataSize
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetReplicatedDataSize() *int64 {
	return s.ReplicatedDataSize
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetTotalDataSize() *int64 {
	return s.TotalDataSize
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) GetTotalRepDataSize() *int64 {
	return s.TotalRepDataSize
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetBackupRegion(v string) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.BackupRegion = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetCreateTime(v string) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.CreateTime = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetId(v int64) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.Id = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetLastBackupTime(v string) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.LastBackupTime = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetProjectName(v string) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.ProjectName = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetRegion(v string) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.Region = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetRepFlowDataSize(v int64) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.RepFlowDataSize = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetReplicatedDataSize(v int64) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.ReplicatedDataSize = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetTotalDataSize(v int64) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.TotalDataSize = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) SetTotalRepDataSize(v int64) *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications {
	s.TotalRepDataSize = &v
	return s
}

func (s *ListCrossRegionReplicationsResponseBodyDataCrossRegionReplications) Validate() error {
	return dara.Validate(s)
}
