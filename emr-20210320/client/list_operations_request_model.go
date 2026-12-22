// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOperationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ListOperationsRequest
	GetClusterId() *string
	SetEndTime(v int64) *ListOperationsRequest
	GetEndTime() *int64
	SetMaxResults(v int32) *ListOperationsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListOperationsRequest
	GetNextToken() *string
	SetOperateUserId(v string) *ListOperationsRequest
	GetOperateUserId() *string
	SetOperationIds(v []*string) *ListOperationsRequest
	GetOperationIds() []*string
	SetOperationState(v string) *ListOperationsRequest
	GetOperationState() *string
	SetOperationStates(v []*string) *ListOperationsRequest
	GetOperationStates() []*string
	SetOperationType(v string) *ListOperationsRequest
	GetOperationType() *string
	SetParentActivityId(v string) *ListOperationsRequest
	GetParentActivityId() *string
	SetRegionId(v string) *ListOperationsRequest
	GetRegionId() *string
	SetStartTime(v int64) *ListOperationsRequest
	GetStartTime() *int64
	SetStatusSummary(v string) *ListOperationsRequest
	GetStatusSummary() *string
	SetTags(v []*Tag) *ListOperationsRequest
	GetTags() []*Tag
	SetTargetResourceType(v string) *ListOperationsRequest
	GetTargetResourceType() *string
}

type ListOperationsRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// C-C95F0A39D8FF****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The end time of the query. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1628589439114
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The maximum number of records to return in a single call. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that specifies the start position for the query. Leave this parameter empty to start from the beginning.
	//
	// example:
	//
	// 0
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 170906468757****
	OperateUserId *string `json:"OperateUserId,omitempty" xml:"OperateUserId,omitempty"`
	// The list of operation IDs.
	//
	// example:
	//
	// ["op-123231"]
	OperationIds []*string `json:"OperationIds,omitempty" xml:"OperationIds,omitempty" type:"Repeated"`
	// The operation status. Valid values:
	//
	// - HUMAN_PROCESSING: Pending manual processing.
	//
	// - COMPLETED: Completed.
	//
	// - FAILED: Failed.
	//
	// - IN_PROGRESS: In progress.
	//
	// - RUNNING: Running.
	//
	// - TERMINATED: Terminated.
	//
	// example:
	//
	// COMPLETED
	OperationState *string `json:"OperationState,omitempty" xml:"OperationState,omitempty"`
	// The list of operation statuses.
	//
	// example:
	//
	// ["COMPLETED"]
	OperationStates []*string `json:"OperationStates,omitempty" xml:"OperationStates,omitempty" type:"Repeated"`
	// The operation type. Valid values:
	//
	// - RELEASE_CLUSTER
	//
	// - CREATE_CLUSTER
	//
	// - DEPLOY_SERVICE_FOR_CREATE_CLUSTER
	//
	// - RESIZE_CLUSTER
	//
	// - ELASTIC_RELEASE_CLUSTER_HOST_GROUP_GRACEFULLY
	//
	// - ELASTIC_RELEASE_CLUSTER_HOST_GROUP
	//
	// - REPLACE_DISK
	//
	// - MODIFY_CLUSTER_SERVICE_CONFIG
	//
	// - CLUSTER_SERVICE_ACTION
	//
	// - REPLACE_DISK_FOR_ADMIN
	//
	// - RESTART_CLUSTER_HOST_GROUP
	//
	// - RESTART_CLUSTER_HOST
	//
	// - RESIZE_CLUSTER_DISK
	//
	// - RESIZE_HOST_DISK
	//
	// - CREATE_ORDER
	//
	// - QUERY_PRICE
	//
	// example:
	//
	// CREATE_CLUSTER
	OperationType *string `json:"OperationType,omitempty" xml:"OperationType,omitempty"`
	// The ID of the parent activity.
	//
	// example:
	//
	// 9E3A7161-EB7B-172B-8D18-FFB06BA3****
	ParentActivityId *string `json:"ParentActivityId,omitempty" xml:"ParentActivityId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1628589439114
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The additional information about the activity status. For example, if a failed task exists, the value is EXIST_FAILED_TASK.
	//
	// example:
	//
	// EXIST_FAILED_TASK
	StatusSummary *string `json:"StatusSummary,omitempty" xml:"StatusSummary,omitempty"`
	// The list of tags.
	Tags []*Tag `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The target resource type.
	//
	// example:
	//
	// cluster
	TargetResourceType *string `json:"TargetResourceType,omitempty" xml:"TargetResourceType,omitempty"`
}

func (s ListOperationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOperationsRequest) GoString() string {
	return s.String()
}

func (s *ListOperationsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListOperationsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListOperationsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListOperationsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListOperationsRequest) GetOperateUserId() *string {
	return s.OperateUserId
}

func (s *ListOperationsRequest) GetOperationIds() []*string {
	return s.OperationIds
}

func (s *ListOperationsRequest) GetOperationState() *string {
	return s.OperationState
}

func (s *ListOperationsRequest) GetOperationStates() []*string {
	return s.OperationStates
}

func (s *ListOperationsRequest) GetOperationType() *string {
	return s.OperationType
}

func (s *ListOperationsRequest) GetParentActivityId() *string {
	return s.ParentActivityId
}

func (s *ListOperationsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListOperationsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListOperationsRequest) GetStatusSummary() *string {
	return s.StatusSummary
}

func (s *ListOperationsRequest) GetTags() []*Tag {
	return s.Tags
}

func (s *ListOperationsRequest) GetTargetResourceType() *string {
	return s.TargetResourceType
}

func (s *ListOperationsRequest) SetClusterId(v string) *ListOperationsRequest {
	s.ClusterId = &v
	return s
}

func (s *ListOperationsRequest) SetEndTime(v int64) *ListOperationsRequest {
	s.EndTime = &v
	return s
}

func (s *ListOperationsRequest) SetMaxResults(v int32) *ListOperationsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListOperationsRequest) SetNextToken(v string) *ListOperationsRequest {
	s.NextToken = &v
	return s
}

func (s *ListOperationsRequest) SetOperateUserId(v string) *ListOperationsRequest {
	s.OperateUserId = &v
	return s
}

func (s *ListOperationsRequest) SetOperationIds(v []*string) *ListOperationsRequest {
	s.OperationIds = v
	return s
}

func (s *ListOperationsRequest) SetOperationState(v string) *ListOperationsRequest {
	s.OperationState = &v
	return s
}

func (s *ListOperationsRequest) SetOperationStates(v []*string) *ListOperationsRequest {
	s.OperationStates = v
	return s
}

func (s *ListOperationsRequest) SetOperationType(v string) *ListOperationsRequest {
	s.OperationType = &v
	return s
}

func (s *ListOperationsRequest) SetParentActivityId(v string) *ListOperationsRequest {
	s.ParentActivityId = &v
	return s
}

func (s *ListOperationsRequest) SetRegionId(v string) *ListOperationsRequest {
	s.RegionId = &v
	return s
}

func (s *ListOperationsRequest) SetStartTime(v int64) *ListOperationsRequest {
	s.StartTime = &v
	return s
}

func (s *ListOperationsRequest) SetStatusSummary(v string) *ListOperationsRequest {
	s.StatusSummary = &v
	return s
}

func (s *ListOperationsRequest) SetTags(v []*Tag) *ListOperationsRequest {
	s.Tags = v
	return s
}

func (s *ListOperationsRequest) SetTargetResourceType(v string) *ListOperationsRequest {
	s.TargetResourceType = &v
	return s
}

func (s *ListOperationsRequest) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
