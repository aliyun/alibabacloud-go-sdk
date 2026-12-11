// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEvaluator interface {
  dara.Model
  String() string
  GoString() string
  SetConfig(v map[string]interface{}) *Evaluator
  GetConfig() map[string]interface{} 
  SetEvaluatorRef(v string) *Evaluator
  GetEvaluatorRef() *string 
  SetFilters(v map[string]interface{}) *Evaluator
  GetFilters() map[string]interface{} 
  SetName(v string) *Evaluator
  GetName() *string 
  SetResultName(v string) *Evaluator
  GetResultName() *string 
  SetResultType(v string) *Evaluator
  GetResultType() *string 
  SetType(v string) *Evaluator
  GetType() *string 
  SetVariableExtractorMapping(v map[string]*EvaluatorVariableExtractorMappingValue) *Evaluator
  GetVariableExtractorMapping() map[string]*EvaluatorVariableExtractorMappingValue 
  SetVariableMapping(v map[string]*string) *Evaluator
  GetVariableMapping() map[string]*string 
  SetVariableValueMapping(v map[string]*string) *Evaluator
  GetVariableValueMapping() map[string]*string 
}

type Evaluator struct {
  // The runtime configuration of the evaluator. For inline LLM evaluators, configurations such as prompt must be included. This parameter is usually not specified when referencing an existing evaluator, unless runtime parameters such as the version need to be specified.
  // 
  // example:
  // 
  // {"version":"1.0.0"}
  Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
  // The reference name of a registered evaluator. If specified, the evaluator definition is loaded based on this reference first. Both built-in and custom evaluators are supported.
  // 
  // example:
  // 
  // Builtin.agent_task_completion
  EvaluatorRef *string `json:"evaluatorRef,omitempty" xml:"evaluatorRef,omitempty"`
  // The evaluator-level data filtering conditions. These conditions take effect together with the task-level dataFilter.query.
  // 
  // example:
  // 
  // {"query":"serviceName=\"checkout-service\""}
  Filters map[string]interface{} `json:"filters,omitempty" xml:"filters,omitempty"`
  // The name of the evaluator. This parameter is required for inline evaluators when evaluatorRef is not specified. The evaluatorRef or name must be unique within the same task.
  // 
  // example:
  // 
  // agent_task_completion
  Name *string `json:"name,omitempty" xml:"name,omitempty"`
  // The field name of the evaluation result. This parameter is required for inline evaluators. If not specified when referencing an existing evaluator, the metricName in the evaluator definition is used.
  // 
  // example:
  // 
  // agent_task_completion
  ResultName *string `json:"resultName,omitempty" xml:"resultName,omitempty"`
  // The type of the evaluation result. This parameter is required for inline evaluators. If not specified when referencing an existing evaluator, the default value is score.
  // 
  // example:
  // 
  // score
  ResultType *string `json:"resultType,omitempty" xml:"resultType,omitempty"`
  // The type of the evaluator. Default value: LLM. Inline CODE evaluators are not supported. For the CODE type, reference an existing evaluator by using evaluatorRef.
  // 
  // example:
  // 
  // AGENT
  Type *string `json:"type,omitempty" xml:"type,omitempty"`
  // The mapping relationship of variable extraction rules, which maps evaluator variables to a portion of the evaluation data field content. This is applicable when the variable value is a small segment of the field content rather than the entire field. This parameter shares the same variable name key space with variableMapping. You can only choose one of them for the same variable. Duplicate configurations cause an error. When referencing an existing evaluator, the variable names must exist in the evaluator definition. You can call ListTraceFieldExtractionsPreview to run a test and verify the configuration before saving it.
  VariableExtractorMapping map[string]*EvaluatorVariableExtractorMappingValue `json:"variableExtractorMapping,omitempty" xml:"variableExtractorMapping,omitempty"`
  // The variable mapping relationship, which maps evaluator variables to evaluation data fields. This parameter is required for inline LLM or AGENT evaluators. When referencing an existing evaluator, the variable names must exist in the evaluator definition.
  // 
  // example:
  // 
  // {"input":"trace.input","output":"trace.output","agent_trajectory":"trace.agent_trajectory"}
  VariableMapping map[string]*string `json:"variableMapping,omitempty" xml:"variableMapping,omitempty"`
  // The fixed literal mapping of evaluator variables. The key is the variable name declared in the variables of the evaluator configuration, and the value is the string passed directly to the evaluator. For multi-select variables, encode the values of the selected options as a JSON array string, such as `{"check_items":"[\"PIC-01\",\"DLG-02\"]"}`.
  // 
  // example:
  // 
  // {"check_items":"[\"PIC-01\",\"DLG-02\"]"}
  VariableValueMapping map[string]*string `json:"variableValueMapping,omitempty" xml:"variableValueMapping,omitempty"`
}

func (s Evaluator) String() string {
  return dara.Prettify(s)
}

func (s Evaluator) GoString() string {
  return s.String()
}

func (s *Evaluator) GetConfig() map[string]interface{}  {
  return s.Config
}

func (s *Evaluator) GetEvaluatorRef() *string  {
  return s.EvaluatorRef
}

func (s *Evaluator) GetFilters() map[string]interface{}  {
  return s.Filters
}

func (s *Evaluator) GetName() *string  {
  return s.Name
}

func (s *Evaluator) GetResultName() *string  {
  return s.ResultName
}

func (s *Evaluator) GetResultType() *string  {
  return s.ResultType
}

func (s *Evaluator) GetType() *string  {
  return s.Type
}

func (s *Evaluator) GetVariableExtractorMapping() map[string]*EvaluatorVariableExtractorMappingValue  {
  return s.VariableExtractorMapping
}

func (s *Evaluator) GetVariableMapping() map[string]*string  {
  return s.VariableMapping
}

func (s *Evaluator) GetVariableValueMapping() map[string]*string  {
  return s.VariableValueMapping
}

func (s *Evaluator) SetConfig(v map[string]interface{}) *Evaluator {
  s.Config = v
  return s
}

func (s *Evaluator) SetEvaluatorRef(v string) *Evaluator {
  s.EvaluatorRef = &v
  return s
}

func (s *Evaluator) SetFilters(v map[string]interface{}) *Evaluator {
  s.Filters = v
  return s
}

func (s *Evaluator) SetName(v string) *Evaluator {
  s.Name = &v
  return s
}

func (s *Evaluator) SetResultName(v string) *Evaluator {
  s.ResultName = &v
  return s
}

func (s *Evaluator) SetResultType(v string) *Evaluator {
  s.ResultType = &v
  return s
}

func (s *Evaluator) SetType(v string) *Evaluator {
  s.Type = &v
  return s
}

func (s *Evaluator) SetVariableExtractorMapping(v map[string]*EvaluatorVariableExtractorMappingValue) *Evaluator {
  s.VariableExtractorMapping = v
  return s
}

func (s *Evaluator) SetVariableMapping(v map[string]*string) *Evaluator {
  s.VariableMapping = v
  return s
}

func (s *Evaluator) SetVariableValueMapping(v map[string]*string) *Evaluator {
  s.VariableValueMapping = v
  return s
}

func (s *Evaluator) Validate() error {
  return dara.Validate(s)
}

