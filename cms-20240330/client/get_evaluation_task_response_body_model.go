// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEvaluationTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetChannel(v string) *GetEvaluationTaskResponseBody
	GetChannel() *string
	SetConfig(v map[string]*string) *GetEvaluationTaskResponseBody
	GetConfig() map[string]*string
	SetCreatedAt(v int32) *GetEvaluationTaskResponseBody
	GetCreatedAt() *int32
	SetDataFilter(v string) *GetEvaluationTaskResponseBody
	GetDataFilter() *string
	SetDataType(v string) *GetEvaluationTaskResponseBody
	GetDataType() *string
	SetDescription(v string) *GetEvaluationTaskResponseBody
	GetDescription() *string
	SetEvaluators(v []*Evaluator) *GetEvaluationTaskResponseBody
	GetEvaluators() []*Evaluator
	SetRegionId(v string) *GetEvaluationTaskResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetEvaluationTaskResponseBody
	GetRequestId() *string
	SetRunStrategies(v string) *GetEvaluationTaskResponseBody
	GetRunStrategies() *string
	SetStatus(v string) *GetEvaluationTaskResponseBody
	GetStatus() *string
	SetTags(v map[string]*string) *GetEvaluationTaskResponseBody
	GetTags() map[string]*string
	SetTaskId(v string) *GetEvaluationTaskResponseBody
	GetTaskId() *string
	SetTaskMode(v string) *GetEvaluationTaskResponseBody
	GetTaskMode() *string
	SetTaskName(v string) *GetEvaluationTaskResponseBody
	GetTaskName() *string
	SetUpdatedAt(v int32) *GetEvaluationTaskResponseBody
	GetUpdatedAt() *int32
	SetWorkspace(v string) *GetEvaluationTaskResponseBody
	GetWorkspace() *string
}

type GetEvaluationTaskResponseBody struct {
	// The channel identifier of the evaluation task, which can be used to filter the evaluation task list.
	//
	// example:
	//
	// console
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The configuration items of the evaluation task, returned as a map of configuration keys to string values.
	//
	// example:
	//
	// {"dataScope":"trace"}
	Config map[string]*string `json:"config,omitempty" xml:"config,omitempty"`
	// The creation time of the evaluation task, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1782816000
	CreatedAt *int32 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The conditions used to filter the data to be evaluated, returned as a JSON string.
	//
	// example:
	//
	// {"query":"serviceName=\"checkout-service\"","maxRecords":10,"samplingRate":100}
	DataFilter *string `json:"dataFilter,omitempty" xml:"dataFilter,omitempty"`
	// The data type processed by the evaluation task.
	//
	// example:
	//
	// trace
	DataType *string `json:"dataType,omitempty" xml:"dataType,omitempty"`
	// The description provided by the user for the evaluation task.
	//
	// example:
	//
	// Evaluate the accuracy and relevance of answers in customer service Q&A
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of evaluators used by the task.
	Evaluators []*Evaluator `json:"evaluators,omitempty" xml:"evaluators,omitempty" type:"Repeated"`
	// The ID of the region where the evaluation task resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12A345B6-7890-412C-A123-45D678EF9A0B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The run strategies of the evaluation task, returned as a JSON string, which describes how the task continuously evaluates new data or retrospectively evaluates historical data.
	//
	// example:
	//
	// {"continuous":{"enabled":true,"intervalUnit":"HOUR","intervalValue":1,"dataDelayMinutes":5}}
	RunStrategies *string `json:"runStrategies,omitempty" xml:"runStrategies,omitempty"`
	// The current execution status of the evaluation task.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The tags of the evaluation task, returned as a map of tag keys to string values.
	//
	// example:
	//
	// {"env":"test"}
	Tags map[string]*string `json:"tags,omitempty" xml:"tags,omitempty"`
	// The ID of the evaluation task.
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
	// Customer service Q&A quality evaluation
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// The time when the evaluation task was last modified, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1782816600
	UpdatedAt *int32 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The name of the workspace to which the evaluation task belongs.
	//
	// example:
	//
	// ai-evaluation-demo
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetEvaluationTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEvaluationTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetEvaluationTaskResponseBody) GetChannel() *string {
	return s.Channel
}

func (s *GetEvaluationTaskResponseBody) GetConfig() map[string]*string {
	return s.Config
}

func (s *GetEvaluationTaskResponseBody) GetCreatedAt() *int32 {
	return s.CreatedAt
}

func (s *GetEvaluationTaskResponseBody) GetDataFilter() *string {
	return s.DataFilter
}

func (s *GetEvaluationTaskResponseBody) GetDataType() *string {
	return s.DataType
}

func (s *GetEvaluationTaskResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetEvaluationTaskResponseBody) GetEvaluators() []*Evaluator {
	return s.Evaluators
}

func (s *GetEvaluationTaskResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetEvaluationTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEvaluationTaskResponseBody) GetRunStrategies() *string {
	return s.RunStrategies
}

func (s *GetEvaluationTaskResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetEvaluationTaskResponseBody) GetTags() map[string]*string {
	return s.Tags
}

func (s *GetEvaluationTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *GetEvaluationTaskResponseBody) GetTaskMode() *string {
	return s.TaskMode
}

func (s *GetEvaluationTaskResponseBody) GetTaskName() *string {
	return s.TaskName
}

func (s *GetEvaluationTaskResponseBody) GetUpdatedAt() *int32 {
	return s.UpdatedAt
}

func (s *GetEvaluationTaskResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetEvaluationTaskResponseBody) SetChannel(v string) *GetEvaluationTaskResponseBody {
	s.Channel = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetConfig(v map[string]*string) *GetEvaluationTaskResponseBody {
	s.Config = v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetCreatedAt(v int32) *GetEvaluationTaskResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetDataFilter(v string) *GetEvaluationTaskResponseBody {
	s.DataFilter = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetDataType(v string) *GetEvaluationTaskResponseBody {
	s.DataType = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetDescription(v string) *GetEvaluationTaskResponseBody {
	s.Description = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetEvaluators(v []*Evaluator) *GetEvaluationTaskResponseBody {
	s.Evaluators = v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetRegionId(v string) *GetEvaluationTaskResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetRequestId(v string) *GetEvaluationTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetRunStrategies(v string) *GetEvaluationTaskResponseBody {
	s.RunStrategies = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetStatus(v string) *GetEvaluationTaskResponseBody {
	s.Status = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetTags(v map[string]*string) *GetEvaluationTaskResponseBody {
	s.Tags = v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetTaskId(v string) *GetEvaluationTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetTaskMode(v string) *GetEvaluationTaskResponseBody {
	s.TaskMode = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetTaskName(v string) *GetEvaluationTaskResponseBody {
	s.TaskName = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetUpdatedAt(v int32) *GetEvaluationTaskResponseBody {
	s.UpdatedAt = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) SetWorkspace(v string) *GetEvaluationTaskResponseBody {
	s.Workspace = &v
	return s
}

func (s *GetEvaluationTaskResponseBody) Validate() error {
	if s.Evaluators != nil {
		for _, item := range s.Evaluators {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
