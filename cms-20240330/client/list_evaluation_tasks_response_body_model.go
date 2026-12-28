// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEvaluationTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvaluationTasks(v []*ListEvaluationTasksResponseBodyEvaluationTasks) *ListEvaluationTasksResponseBody
	GetEvaluationTasks() []*ListEvaluationTasksResponseBodyEvaluationTasks
	SetMaxResults(v int32) *ListEvaluationTasksResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEvaluationTasksResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEvaluationTasksResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListEvaluationTasksResponseBody
	GetTotalCount() *int32
}

type ListEvaluationTasksResponseBody struct {
	// The list of evaluation tasks returned in this query. Each element contains information such as the task ID, name, and status.
	EvaluationTasks []*ListEvaluationTasksResponseBodyEvaluationTasks `json:"evaluationTasks,omitempty" xml:"evaluationTasks,omitempty" type:"Repeated"`
	// The maximum number of tasks per page in this paging query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token returned in this query for the next paging query.
	//
	// example:
	//
	// eyJsYXN0SWQiOjEwMSwib2Zmc2V0IjoyMH0=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12A345B6-7890-412C-A123-45D678EF9A0B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of evaluation tasks that meet the query conditions.
	//
	// example:
	//
	// 25
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListEvaluationTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEvaluationTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListEvaluationTasksResponseBody) GetEvaluationTasks() []*ListEvaluationTasksResponseBodyEvaluationTasks {
	return s.EvaluationTasks
}

func (s *ListEvaluationTasksResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEvaluationTasksResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEvaluationTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEvaluationTasksResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListEvaluationTasksResponseBody) SetEvaluationTasks(v []*ListEvaluationTasksResponseBodyEvaluationTasks) *ListEvaluationTasksResponseBody {
	s.EvaluationTasks = v
	return s
}

func (s *ListEvaluationTasksResponseBody) SetMaxResults(v int32) *ListEvaluationTasksResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEvaluationTasksResponseBody) SetNextToken(v string) *ListEvaluationTasksResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEvaluationTasksResponseBody) SetRequestId(v string) *ListEvaluationTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEvaluationTasksResponseBody) SetTotalCount(v int32) *ListEvaluationTasksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListEvaluationTasksResponseBody) Validate() error {
	if s.EvaluationTasks != nil {
		for _, item := range s.EvaluationTasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEvaluationTasksResponseBodyEvaluationTasks struct {
	// The data source and execution configurations of the evaluation task. The key is the configuration item name, and the value is a string.
	//
	// example:
	//
	// {"dataScope":"trace"}
	Config map[string]*string `json:"config,omitempty" xml:"config,omitempty"`
	// The creation time of the evaluation task, as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1782816000
	CreatedAt *int32 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The data source type of the evaluation task, such as application call traces.
	//
	// example:
	//
	// trace
	DataType *string `json:"dataType,omitempty" xml:"dataType,omitempty"`
	// The description of the purpose or content of the evaluation task.
	//
	// example:
	//
	// Evaluate the response quality of the conversation trace
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The summary of the evaluator configurations selected for the evaluation task, returned as a JSON array string.
	//
	// example:
	//
	// [{"name":"answer_quality"}]
	Evaluators *string `json:"evaluators,omitempty" xml:"evaluators,omitempty"`
	// The run strategy configurations of the evaluation task, returned as a JSON string. Run strategies are used to specify execution methods such as continuous evaluation or historical data evaluation.
	//
	// example:
	//
	// {"continuous":{"enabled":true,"intervalUnit":"HOUR","intervalValue":1,"dataDelayMinutes":5}}
	RunStrategies *string `json:"runStrategies,omitempty" xml:"runStrategies,omitempty"`
	// The current status of the evaluation task, such as running or completed.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The tag key-value pairs of the evaluation task. The key is the tag name, and the value is a string.
	//
	// example:
	//
	// {"env":"test"}
	Tags map[string]*string `json:"tags,omitempty" xml:"tags,omitempty"`
	// The unique identifier of the evaluation task.
	//
	// example:
	//
	// demo-task-27b495e163a80c2df7be4951638acdfb
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The execution mode adopted by the evaluation task.
	//
	// example:
	//
	// batch
	TaskMode *string `json:"taskMode,omitempty" xml:"taskMode,omitempty"`
	// The name of the evaluation task.
	//
	// example:
	//
	// trace_quality_eval
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// The time when the evaluation task was last updated, as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1782816600
	UpdatedAt *int32 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListEvaluationTasksResponseBodyEvaluationTasks) String() string {
	return dara.Prettify(s)
}

func (s ListEvaluationTasksResponseBodyEvaluationTasks) GoString() string {
	return s.String()
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetConfig() map[string]*string {
	return s.Config
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetCreatedAt() *int32 {
	return s.CreatedAt
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetDataType() *string {
	return s.DataType
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetDescription() *string {
	return s.Description
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetEvaluators() *string {
	return s.Evaluators
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetRunStrategies() *string {
	return s.RunStrategies
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetStatus() *string {
	return s.Status
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetTags() map[string]*string {
	return s.Tags
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetTaskMode() *string {
	return s.TaskMode
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetTaskName() *string {
	return s.TaskName
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) GetUpdatedAt() *int32 {
	return s.UpdatedAt
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetConfig(v map[string]*string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.Config = v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetCreatedAt(v int32) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.CreatedAt = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetDataType(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.DataType = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetDescription(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.Description = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetEvaluators(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.Evaluators = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetRunStrategies(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.RunStrategies = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetStatus(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.Status = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetTags(v map[string]*string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.Tags = v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetTaskId(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.TaskId = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetTaskMode(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.TaskMode = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetTaskName(v string) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.TaskName = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) SetUpdatedAt(v int32) *ListEvaluationTasksResponseBodyEvaluationTasks {
	s.UpdatedAt = &v
	return s
}

func (s *ListEvaluationTasksResponseBodyEvaluationTasks) Validate() error {
	return dara.Validate(s)
}
