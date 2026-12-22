// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOperationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListOperationsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListOperationsResponseBody
	GetNextToken() *string
	SetOperations(v []*ListOperationsResponseBodyOperations) *ListOperationsResponseBody
	GetOperations() []*ListOperationsResponseBodyOperations
	SetRequestId(v string) *ListOperationsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListOperationsResponseBody
	GetTotalCount() *int32
}

type ListOperationsResponseBody struct {
	// The maximum number of records returned for the current request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that indicates the position of the next read. An empty value indicates that all data has been read.
	//
	// example:
	//
	// 1
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The list of operations.
	Operations []*ListOperationsResponseBodyOperations `json:"Operations,omitempty" xml:"Operations,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 9E3A7161-EB7B-172B-8D18-FFB06BA3****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records that meet the conditions of the current request.
	//
	// example:
	//
	// 20
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListOperationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListOperationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListOperationsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListOperationsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListOperationsResponseBody) GetOperations() []*ListOperationsResponseBodyOperations {
	return s.Operations
}

func (s *ListOperationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListOperationsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListOperationsResponseBody) SetMaxResults(v int32) *ListOperationsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListOperationsResponseBody) SetNextToken(v string) *ListOperationsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListOperationsResponseBody) SetOperations(v []*ListOperationsResponseBodyOperations) *ListOperationsResponseBody {
	s.Operations = v
	return s
}

func (s *ListOperationsResponseBody) SetRequestId(v string) *ListOperationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListOperationsResponseBody) SetTotalCount(v int32) *ListOperationsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListOperationsResponseBody) Validate() error {
	if s.Operations != nil {
		for _, item := range s.Operations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListOperationsResponseBodyOperations struct {
	// The cluster ID.
	//
	// example:
	//
	// C-C95F0A39D8FF****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The time consumed by the operation, in milliseconds.
	//
	// example:
	//
	// 1000
	CostTime *int64 `json:"CostTime,omitempty" xml:"CostTime,omitempty"`
	// The time when the operation was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1628589439114
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description.
	//
	// example:
	//
	// start
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The time when the operation ended. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1628589439114
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the user who performed the operation.
	//
	// example:
	//
	// 170906468757****
	OperateUserId *string `json:"OperateUserId,omitempty" xml:"OperateUserId,omitempty"`
	// The cluster operation data.
	OperationData *OperationData `json:"OperationData,omitempty" xml:"OperationData,omitempty"`
	// The operation ID.
	//
	// example:
	//
	// 9E3A7161-EB7B-172B-8D18-FFB06BA3****
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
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
	// Deprecated
	//
	// The operation status. Valid values:
	//
	// - HUMAN_PROCESSING
	//
	// - COMPLETED
	//
	// - FAILED
	//
	// - IN_PROGRESS
	//
	// example:
	//
	// COMPLETED
	OperationStatus *string `json:"OperationStatus,omitempty" xml:"OperationStatus,omitempty"`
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
	// The current progress of the operation in percentage. Valid values: 0 to 100.
	//
	// example:
	//
	// 60
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The time when the operation started. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1628589439114
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The reason for the failure.
	StateChangeReason *StateChangeReason `json:"StateChangeReason,omitempty" xml:"StateChangeReason,omitempty"`
	// The additional information about the operation status. For example, if a failed task exists, the value is EXIST_FAILED_TASK.
	//
	// example:
	//
	// EXIST_FAILED_TASK
	StatusSummary *string `json:"StatusSummary,omitempty" xml:"StatusSummary,omitempty"`
	// The list of supported operations.
	//
	// example:
	//
	// ["RETRY"]
	SupportActions []*string `json:"SupportActions,omitempty" xml:"SupportActions,omitempty" type:"Repeated"`
	// The resource instances.
	//
	// example:
	//
	// ["c-62096565bc9d****"]
	TargetResourceIds *string `json:"TargetResourceIds,omitempty" xml:"TargetResourceIds,omitempty"`
	// The target resource type.
	//
	// example:
	//
	// cluster
	TargetResourceType *string `json:"TargetResourceType,omitempty" xml:"TargetResourceType,omitempty"`
}

func (s ListOperationsResponseBodyOperations) String() string {
	return dara.Prettify(s)
}

func (s ListOperationsResponseBodyOperations) GoString() string {
	return s.String()
}

func (s *ListOperationsResponseBodyOperations) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListOperationsResponseBodyOperations) GetCostTime() *int64 {
	return s.CostTime
}

func (s *ListOperationsResponseBodyOperations) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListOperationsResponseBodyOperations) GetDescription() *string {
	return s.Description
}

func (s *ListOperationsResponseBodyOperations) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListOperationsResponseBodyOperations) GetOperateUserId() *string {
	return s.OperateUserId
}

func (s *ListOperationsResponseBodyOperations) GetOperationData() *OperationData {
	return s.OperationData
}

func (s *ListOperationsResponseBodyOperations) GetOperationId() *string {
	return s.OperationId
}

func (s *ListOperationsResponseBodyOperations) GetOperationState() *string {
	return s.OperationState
}

func (s *ListOperationsResponseBodyOperations) GetOperationStatus() *string {
	return s.OperationStatus
}

func (s *ListOperationsResponseBodyOperations) GetOperationType() *string {
	return s.OperationType
}

func (s *ListOperationsResponseBodyOperations) GetParentActivityId() *string {
	return s.ParentActivityId
}

func (s *ListOperationsResponseBodyOperations) GetProgress() *int32 {
	return s.Progress
}

func (s *ListOperationsResponseBodyOperations) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListOperationsResponseBodyOperations) GetStateChangeReason() *StateChangeReason {
	return s.StateChangeReason
}

func (s *ListOperationsResponseBodyOperations) GetStatusSummary() *string {
	return s.StatusSummary
}

func (s *ListOperationsResponseBodyOperations) GetSupportActions() []*string {
	return s.SupportActions
}

func (s *ListOperationsResponseBodyOperations) GetTargetResourceIds() *string {
	return s.TargetResourceIds
}

func (s *ListOperationsResponseBodyOperations) GetTargetResourceType() *string {
	return s.TargetResourceType
}

func (s *ListOperationsResponseBodyOperations) SetClusterId(v string) *ListOperationsResponseBodyOperations {
	s.ClusterId = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetCostTime(v int64) *ListOperationsResponseBodyOperations {
	s.CostTime = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetCreateTime(v int64) *ListOperationsResponseBodyOperations {
	s.CreateTime = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetDescription(v string) *ListOperationsResponseBodyOperations {
	s.Description = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetEndTime(v int64) *ListOperationsResponseBodyOperations {
	s.EndTime = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetOperateUserId(v string) *ListOperationsResponseBodyOperations {
	s.OperateUserId = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetOperationData(v *OperationData) *ListOperationsResponseBodyOperations {
	s.OperationData = v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetOperationId(v string) *ListOperationsResponseBodyOperations {
	s.OperationId = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetOperationState(v string) *ListOperationsResponseBodyOperations {
	s.OperationState = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetOperationStatus(v string) *ListOperationsResponseBodyOperations {
	s.OperationStatus = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetOperationType(v string) *ListOperationsResponseBodyOperations {
	s.OperationType = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetParentActivityId(v string) *ListOperationsResponseBodyOperations {
	s.ParentActivityId = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetProgress(v int32) *ListOperationsResponseBodyOperations {
	s.Progress = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetStartTime(v int64) *ListOperationsResponseBodyOperations {
	s.StartTime = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetStateChangeReason(v *StateChangeReason) *ListOperationsResponseBodyOperations {
	s.StateChangeReason = v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetStatusSummary(v string) *ListOperationsResponseBodyOperations {
	s.StatusSummary = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetSupportActions(v []*string) *ListOperationsResponseBodyOperations {
	s.SupportActions = v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetTargetResourceIds(v string) *ListOperationsResponseBodyOperations {
	s.TargetResourceIds = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) SetTargetResourceType(v string) *ListOperationsResponseBodyOperations {
	s.TargetResourceType = &v
	return s
}

func (s *ListOperationsResponseBodyOperations) Validate() error {
	if s.OperationData != nil {
		if err := s.OperationData.Validate(); err != nil {
			return err
		}
	}
	if s.StateChangeReason != nil {
		if err := s.StateChangeReason.Validate(); err != nil {
			return err
		}
	}
	return nil
}
