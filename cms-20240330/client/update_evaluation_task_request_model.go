// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEvaluationTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannel(v string) *UpdateEvaluationTaskRequest
	GetChannel() *string
	SetConfig(v map[string]*string) *UpdateEvaluationTaskRequest
	GetConfig() map[string]*string
	SetDataFilter(v string) *UpdateEvaluationTaskRequest
	GetDataFilter() *string
	SetDescription(v string) *UpdateEvaluationTaskRequest
	GetDescription() *string
	SetEvaluators(v []*Evaluator) *UpdateEvaluationTaskRequest
	GetEvaluators() []*Evaluator
	SetRunStrategies(v string) *UpdateEvaluationTaskRequest
	GetRunStrategies() *string
	SetStatus(v string) *UpdateEvaluationTaskRequest
	GetStatus() *string
	SetTags(v map[string]*string) *UpdateEvaluationTaskRequest
	GetTags() map[string]*string
}

type UpdateEvaluationTaskRequest struct {
	// The channel identifier associated with the evaluation task, which corresponds to the channel filter field in list queries.
	//
	// example:
	//
	// console
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The configuration items of the evaluation task. The key is the configuration item name and the value is a string. In the example, `dataScope` is set to `trace`, indicating that the entire call chain is used as the evaluation scope.
	//
	// example:
	//
	// {"dataScope":"trace"}
	Config map[string]*string `json:"config,omitempty" xml:"config,omitempty"`
	// The filter conditions for the evaluation data, used to limit the scope of data included in the evaluation. Passed as a JSON string. The example filters by service name and specifies the maximum number of records and the sampling ratio.
	//
	// example:
	//
	// {"query":"serviceName=\"checkout-service\"","maxRecords":10,"samplingRate":100}
	DataFilter *string `json:"dataFilter,omitempty" xml:"dataFilter,omitempty"`
	// The description of the evaluation task, used to record the purpose of the task.
	//
	// example:
	//
	// Evaluate the quality of customer service Q&A responses
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of evaluators used by the evaluation task. Each item is the configuration of an evaluator.
	Evaluators []*Evaluator `json:"evaluators,omitempty" xml:"evaluators,omitempty" type:"Repeated"`
	// The run strategies for the evaluation task, used to set the execution method of the task. Passed as a JSON string. The example performs continuous evaluation on new data every hour with a data delay of 5 minutes.
	//
	// example:
	//
	// {"continuous":{"enabled":true,"intervalUnit":"HOUR","intervalValue":1,"dataDelayMinutes":5}}
	RunStrategies *string `json:"runStrategies,omitempty" xml:"runStrategies,omitempty"`
	// The status of the evaluation task. The example value `Terminated` indicates that the task is manually terminated. Confirm your intent to terminate the task before passing this value.
	//
	// example:
	//
	// Terminated
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The tags of the evaluation task. The key is the tag name and the value is a string.
	//
	// example:
	//
	// {"scenario":"customer-support"}
	Tags map[string]*string `json:"tags,omitempty" xml:"tags,omitempty"`
}

func (s UpdateEvaluationTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluationTaskRequest) GoString() string {
	return s.String()
}

func (s *UpdateEvaluationTaskRequest) GetChannel() *string {
	return s.Channel
}

func (s *UpdateEvaluationTaskRequest) GetConfig() map[string]*string {
	return s.Config
}

func (s *UpdateEvaluationTaskRequest) GetDataFilter() *string {
	return s.DataFilter
}

func (s *UpdateEvaluationTaskRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateEvaluationTaskRequest) GetEvaluators() []*Evaluator {
	return s.Evaluators
}

func (s *UpdateEvaluationTaskRequest) GetRunStrategies() *string {
	return s.RunStrategies
}

func (s *UpdateEvaluationTaskRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateEvaluationTaskRequest) GetTags() map[string]*string {
	return s.Tags
}

func (s *UpdateEvaluationTaskRequest) SetChannel(v string) *UpdateEvaluationTaskRequest {
	s.Channel = &v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetConfig(v map[string]*string) *UpdateEvaluationTaskRequest {
	s.Config = v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetDataFilter(v string) *UpdateEvaluationTaskRequest {
	s.DataFilter = &v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetDescription(v string) *UpdateEvaluationTaskRequest {
	s.Description = &v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetEvaluators(v []*Evaluator) *UpdateEvaluationTaskRequest {
	s.Evaluators = v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetRunStrategies(v string) *UpdateEvaluationTaskRequest {
	s.RunStrategies = &v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetStatus(v string) *UpdateEvaluationTaskRequest {
	s.Status = &v
	return s
}

func (s *UpdateEvaluationTaskRequest) SetTags(v map[string]*string) *UpdateEvaluationTaskRequest {
	s.Tags = v
	return s
}

func (s *UpdateEvaluationTaskRequest) Validate() error {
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
