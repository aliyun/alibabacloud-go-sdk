// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEvaluationTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannel(v string) *CreateEvaluationTaskRequest
	GetChannel() *string
	SetConfig(v map[string]*string) *CreateEvaluationTaskRequest
	GetConfig() map[string]*string
	SetDataFilter(v string) *CreateEvaluationTaskRequest
	GetDataFilter() *string
	SetDataType(v string) *CreateEvaluationTaskRequest
	GetDataType() *string
	SetDescription(v string) *CreateEvaluationTaskRequest
	GetDescription() *string
	SetEvaluators(v []*Evaluator) *CreateEvaluationTaskRequest
	GetEvaluators() []*Evaluator
	SetRunStrategies(v string) *CreateEvaluationTaskRequest
	GetRunStrategies() *string
	SetTags(v map[string]*string) *CreateEvaluationTaskRequest
	GetTags() map[string]*string
	SetTaskMode(v string) *CreateEvaluationTaskRequest
	GetTaskMode() *string
	SetTaskName(v string) *CreateEvaluationTaskRequest
	GetTaskName() *string
}

type CreateEvaluationTaskRequest struct {
	// The source channel of the evaluation task.
	//
	// example:
	//
	// console
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The configuration items of the evaluation task, passed as key-value pairs. The value of a configuration item is a string. In the example, `dataScope` indicates the level of trace evaluation.
	//
	// example:
	//
	// {"dataScope":"trace"}
	Config map[string]*string `json:"config,omitempty" xml:"config,omitempty"`
	// Filters the data to be evaluated to limit the scope of data involved in the current evaluation. Trace evaluation can be filtered by service name. The example is represented as a JSON string.
	//
	// example:
	//
	// {"query":"serviceName=\"checkout-service\"","maxRecords":10,"samplingRate":100}
	DataFilter *string `json:"dataFilter,omitempty" xml:"dataFilter,omitempty"`
	// The type of data to be evaluated. `trace` indicates application trace data.
	//
	// example:
	//
	// trace
	DataType *string `json:"dataType,omitempty" xml:"dataType,omitempty"`
	// The description of the evaluation task, which can be used to record the evaluation purpose.
	//
	// example:
	//
	// Evaluate the response quality of customer service Q&A
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of evaluators to execute the current evaluation. Each element configures one evaluator.
	Evaluators []*Evaluator `json:"evaluators,omitempty" xml:"evaluators,omitempty" type:"Repeated"`
	// The run strategies of the evaluation task, used to configure when to evaluate the selected data. Continuous evaluation processes new data at configured intervals. The example is represented as a JSON string.
	//
	// example:
	//
	// {"continuous":{"enabled":true,"intervalUnit":"HOUR","intervalValue":1,"dataDelayMinutes":5}}
	RunStrategies *string `json:"runStrategies,omitempty" xml:"runStrategies,omitempty"`
	// The tags of the evaluation task, passed as key-value pairs with string values. For example, you can use the key `env` and the value `dev` to indicate the development environment.
	//
	// example:
	//
	// {"env":"dev"}
	Tags map[string]*string `json:"tags,omitempty" xml:"tags,omitempty"`
	// The execution mode adopted by the evaluation task.
	//
	// example:
	//
	// batch
	TaskMode *string `json:"taskMode,omitempty" xml:"taskMode,omitempty"`
	// The name of the evaluation task, used to identify the task in the task list.
	//
	// example:
	//
	// support-qa-quality
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
}

func (s CreateEvaluationTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEvaluationTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateEvaluationTaskRequest) GetChannel() *string {
	return s.Channel
}

func (s *CreateEvaluationTaskRequest) GetConfig() map[string]*string {
	return s.Config
}

func (s *CreateEvaluationTaskRequest) GetDataFilter() *string {
	return s.DataFilter
}

func (s *CreateEvaluationTaskRequest) GetDataType() *string {
	return s.DataType
}

func (s *CreateEvaluationTaskRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateEvaluationTaskRequest) GetEvaluators() []*Evaluator {
	return s.Evaluators
}

func (s *CreateEvaluationTaskRequest) GetRunStrategies() *string {
	return s.RunStrategies
}

func (s *CreateEvaluationTaskRequest) GetTags() map[string]*string {
	return s.Tags
}

func (s *CreateEvaluationTaskRequest) GetTaskMode() *string {
	return s.TaskMode
}

func (s *CreateEvaluationTaskRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateEvaluationTaskRequest) SetChannel(v string) *CreateEvaluationTaskRequest {
	s.Channel = &v
	return s
}

func (s *CreateEvaluationTaskRequest) SetConfig(v map[string]*string) *CreateEvaluationTaskRequest {
	s.Config = v
	return s
}

func (s *CreateEvaluationTaskRequest) SetDataFilter(v string) *CreateEvaluationTaskRequest {
	s.DataFilter = &v
	return s
}

func (s *CreateEvaluationTaskRequest) SetDataType(v string) *CreateEvaluationTaskRequest {
	s.DataType = &v
	return s
}

func (s *CreateEvaluationTaskRequest) SetDescription(v string) *CreateEvaluationTaskRequest {
	s.Description = &v
	return s
}

func (s *CreateEvaluationTaskRequest) SetEvaluators(v []*Evaluator) *CreateEvaluationTaskRequest {
	s.Evaluators = v
	return s
}

func (s *CreateEvaluationTaskRequest) SetRunStrategies(v string) *CreateEvaluationTaskRequest {
	s.RunStrategies = &v
	return s
}

func (s *CreateEvaluationTaskRequest) SetTags(v map[string]*string) *CreateEvaluationTaskRequest {
	s.Tags = v
	return s
}

func (s *CreateEvaluationTaskRequest) SetTaskMode(v string) *CreateEvaluationTaskRequest {
	s.TaskMode = &v
	return s
}

func (s *CreateEvaluationTaskRequest) SetTaskName(v string) *CreateEvaluationTaskRequest {
	s.TaskName = &v
	return s
}

func (s *CreateEvaluationTaskRequest) Validate() error {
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
