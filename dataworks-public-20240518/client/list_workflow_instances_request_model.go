// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkflowInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizDate(v int64) *ListWorkflowInstancesRequest
	GetBizDate() *int64
	SetEnvType(v string) *ListWorkflowInstancesRequest
	GetEnvType() *string
	SetFilter(v string) *ListWorkflowInstancesRequest
	GetFilter() *string
	SetIds(v []*int64) *ListWorkflowInstancesRequest
	GetIds() []*int64
	SetName(v string) *ListWorkflowInstancesRequest
	GetName() *string
	SetOwner(v string) *ListWorkflowInstancesRequest
	GetOwner() *string
	SetPageNumber(v int32) *ListWorkflowInstancesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListWorkflowInstancesRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListWorkflowInstancesRequest
	GetProjectId() *int64
	SetSortBy(v string) *ListWorkflowInstancesRequest
	GetSortBy() *string
	SetTags(v []*string) *ListWorkflowInstancesRequest
	GetTags() []*string
	SetType(v string) *ListWorkflowInstancesRequest
	GetType() *string
	SetUnifiedWorkflowInstanceId(v int64) *ListWorkflowInstancesRequest
	GetUnifiedWorkflowInstanceId() *int64
	SetWorkflowId(v int64) *ListWorkflowInstancesRequest
	GetWorkflowId() *int64
}

type ListWorkflowInstancesRequest struct {
	// The business date. Typically, this is 00:00:00 of the day before the scheduled time of the periodic instance, in the format of a millisecond-level timestamp, such as 1743350400000.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1710239005403
	BizDate *int64 `json:"BizDate,omitempty" xml:"BizDate,omitempty"`
	// The project environment. Valid values:
	//
	// - Prod: Production.
	//
	// - Dev: Development.
	//
	// example:
	//
	// Prod
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The filter conditions, passed as a JSON string. Multiple conditions must be met simultaneously. Use `status` to filter by instance running status, and `executionDate` to filter by instance creation date. For `executionDate`, enter a 13-digit millisecond-level UNIX timestamp string.
	//
	// example:
	//
	// {
	//
	//     "status": "Success",
	//
	//     "executionDate": "1763481600000"
	//
	// }
	Filter *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The list of workflow instance IDs. You can use this parameter to query multiple workflow instances in batches by their IDs.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
	// The name. Fuzzy match is supported.
	//
	// example:
	//
	// WorkflowInstance1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The account ID of the owner.
	//
	// example:
	//
	// 1000
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the DataWorks workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The list of sort fields. Fields such as scheduled time and start time are supported. The format is "SortField+SortOrder(Desc/Asc)". Asc can be omitted. Valid values for sort fields:
	//
	// - TriggerTime (Desc/Asc)
	//
	// - StartedTime (Desc/Asc)
	//
	// - FinishedTime (Desc/Asc)
	//
	// - CreateTime (Desc/Asc)
	//
	// - Id (Desc/Asc)
	//
	// Default value: Id Desc.
	//
	// example:
	//
	// Id Desc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The list of tags. If an instance matches any of the specified tags, it is returned in the result.
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The type of the workflow instance. Valid values:
	//
	// - Normal: Periodic scheduling.
	//
	// - Manual: Manual task.
	//
	// - SmokeTest: Test.
	//
	// - SupplementData: Data backfill.
	//
	// - ManualWorkflow: Manual workflow.
	//
	// - TriggerWorkflow: Triggered workflow.
	//
	// example:
	//
	// Normal
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The unified workflow instance ID. This field has the same value for all workflow instances within a specific business date under a single trigger.
	//
	// example:
	//
	// 1234
	UnifiedWorkflowInstanceId *int64 `json:"UnifiedWorkflowInstanceId,omitempty" xml:"UnifiedWorkflowInstanceId,omitempty"`
	// The ID of the associated workflow.
	//
	// example:
	//
	// 1234
	WorkflowId *int64 `json:"WorkflowId,omitempty" xml:"WorkflowId,omitempty"`
}

func (s ListWorkflowInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkflowInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListWorkflowInstancesRequest) GetBizDate() *int64 {
	return s.BizDate
}

func (s *ListWorkflowInstancesRequest) GetEnvType() *string {
	return s.EnvType
}

func (s *ListWorkflowInstancesRequest) GetFilter() *string {
	return s.Filter
}

func (s *ListWorkflowInstancesRequest) GetIds() []*int64 {
	return s.Ids
}

func (s *ListWorkflowInstancesRequest) GetName() *string {
	return s.Name
}

func (s *ListWorkflowInstancesRequest) GetOwner() *string {
	return s.Owner
}

func (s *ListWorkflowInstancesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListWorkflowInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListWorkflowInstancesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListWorkflowInstancesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListWorkflowInstancesRequest) GetTags() []*string {
	return s.Tags
}

func (s *ListWorkflowInstancesRequest) GetType() *string {
	return s.Type
}

func (s *ListWorkflowInstancesRequest) GetUnifiedWorkflowInstanceId() *int64 {
	return s.UnifiedWorkflowInstanceId
}

func (s *ListWorkflowInstancesRequest) GetWorkflowId() *int64 {
	return s.WorkflowId
}

func (s *ListWorkflowInstancesRequest) SetBizDate(v int64) *ListWorkflowInstancesRequest {
	s.BizDate = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetEnvType(v string) *ListWorkflowInstancesRequest {
	s.EnvType = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetFilter(v string) *ListWorkflowInstancesRequest {
	s.Filter = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetIds(v []*int64) *ListWorkflowInstancesRequest {
	s.Ids = v
	return s
}

func (s *ListWorkflowInstancesRequest) SetName(v string) *ListWorkflowInstancesRequest {
	s.Name = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetOwner(v string) *ListWorkflowInstancesRequest {
	s.Owner = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetPageNumber(v int32) *ListWorkflowInstancesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetPageSize(v int32) *ListWorkflowInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetProjectId(v int64) *ListWorkflowInstancesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetSortBy(v string) *ListWorkflowInstancesRequest {
	s.SortBy = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetTags(v []*string) *ListWorkflowInstancesRequest {
	s.Tags = v
	return s
}

func (s *ListWorkflowInstancesRequest) SetType(v string) *ListWorkflowInstancesRequest {
	s.Type = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetUnifiedWorkflowInstanceId(v int64) *ListWorkflowInstancesRequest {
	s.UnifiedWorkflowInstanceId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetWorkflowId(v int64) *ListWorkflowInstancesRequest {
	s.WorkflowId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) Validate() error {
	return dara.Validate(s)
}
