// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEmbodiedOperatorTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*ListEmbodiedOperatorTasksResponseBodyItems) *ListEmbodiedOperatorTasksResponseBody
	GetItems() []*ListEmbodiedOperatorTasksResponseBodyItems
	SetMaxResults(v int32) *ListEmbodiedOperatorTasksResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEmbodiedOperatorTasksResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEmbodiedOperatorTasksResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListEmbodiedOperatorTasksResponseBody
	GetSuccess() *bool
}

type ListEmbodiedOperatorTasksResponseBody struct {
	// The list of task summaries that match the filter conditions for the current tenant. For specific fields, refer to the additional response parameter descriptions.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"TaskId":"opt_0123456789abcdef0123456789abcdef","Name":"qc-demo-task","OperatorId":"embodied_precheck_mc","ResolvedVersion":"v1.0.0","State":"succeeded","CancelRequested":false,"CreatedAt":1797590000000,"UpdatedAt":1797590120000,"ResultStatus":"available","ErrorCode":null}]
	Items []*ListEmbodiedOperatorTasksResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The actual page size used for the current page. Valid values: `1` to `100`.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token for the next page. The value is `null` if the current page is the last page.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID, which is used for Tracing Analysis and troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the operation is successful. A value of `true` indicates success. If the operation fails, an error response is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListEmbodiedOperatorTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEmbodiedOperatorTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListEmbodiedOperatorTasksResponseBody) GetItems() []*ListEmbodiedOperatorTasksResponseBodyItems {
	return s.Items
}

func (s *ListEmbodiedOperatorTasksResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEmbodiedOperatorTasksResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEmbodiedOperatorTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEmbodiedOperatorTasksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListEmbodiedOperatorTasksResponseBody) SetItems(v []*ListEmbodiedOperatorTasksResponseBodyItems) *ListEmbodiedOperatorTasksResponseBody {
	s.Items = v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBody) SetMaxResults(v int32) *ListEmbodiedOperatorTasksResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBody) SetNextToken(v string) *ListEmbodiedOperatorTasksResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBody) SetRequestId(v string) *ListEmbodiedOperatorTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBody) SetSuccess(v bool) *ListEmbodiedOperatorTasksResponseBody {
	s.Success = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEmbodiedOperatorTasksResponseBodyItems struct {
	// Indicates whether a cancellation request has been accepted. A value of `true` does not mean that the remote execution has stopped.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	CancelRequested *bool `json:"CancelRequested,omitempty" xml:"CancelRequested,omitempty"`
	// The acceptance time of the task. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1797590000000
	CreatedAt *int64 `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The public error code for the task failure reason. The value is `null` if no task error occurs.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// TaskTimeout
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The display name of the task. If Name is not specified during creation, TaskId is returned.
	//
	// example:
	//
	// qc-demo-task
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The unique identifier of the operator used by the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// embodied_precheck_mc
	OperatorId *string `json:"OperatorId,omitempty" xml:"OperatorId,omitempty"`
	// The operator version fixed at the time of acceptance.
	//
	// This parameter is required.
	//
	// example:
	//
	// v1.0.0
	ResolvedVersion *string `json:"ResolvedVersion,omitempty" xml:"ResolvedVersion,omitempty"`
	// The readiness status of the artifact, which is independent of the execution status. Valid values: `pending` (waiting for results), `available` (readable), `unavailable` (no available artifacts), and `failed` (archiving failed).
	//
	// This parameter is required.
	//
	// example:
	//
	// available
	ResultStatus *string `json:"ResultStatus,omitempty" xml:"ResultStatus,omitempty"`
	// The execution status of the task. Valid values: `accepted`, `submitting`, `queued`, `running`, `cancelling`, `succeeded`, `failed`, `cancelled`, and `unknown`.
	//
	// This parameter is required.
	//
	// example:
	//
	// succeeded
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The unique identifier of the task. The format is `opt_` followed by 32 lowercase hexadecimal characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// opt_0123456789abcdef0123456789abcdef
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The last update time of the task status. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1797590120000
	UpdatedAt *int64 `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s ListEmbodiedOperatorTasksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListEmbodiedOperatorTasksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetCancelRequested() *bool {
	return s.CancelRequested
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetOperatorId() *string {
	return s.OperatorId
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetResolvedVersion() *string {
	return s.ResolvedVersion
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetResultStatus() *string {
	return s.ResultStatus
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetState() *string {
	return s.State
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetTaskId() *string {
	return s.TaskId
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetCancelRequested(v bool) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.CancelRequested = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetCreatedAt(v int64) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetErrorCode(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.ErrorCode = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetName(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetOperatorId(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.OperatorId = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetResolvedVersion(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.ResolvedVersion = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetResultStatus(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.ResultStatus = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetState(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.State = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetTaskId(v string) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.TaskId = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) SetUpdatedAt(v int64) *ListEmbodiedOperatorTasksResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
