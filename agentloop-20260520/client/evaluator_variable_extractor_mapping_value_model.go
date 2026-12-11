// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEvaluatorVariableExtractorMappingValue interface {
  dara.Model
  String() string
  GoString() string
  SetOriginField(v string) *EvaluatorVariableExtractorMappingValue
  GetOriginField() *string 
  SetType(v string) *EvaluatorVariableExtractorMappingValue
  GetType() *string 
  SetExpression(v string) *EvaluatorVariableExtractorMappingValue
  GetExpression() *string 
}

type EvaluatorVariableExtractorMappingValue struct {
  // The evaluation data field to be extracted. The extraction expression applies to the content of this field. This parameter is required when saving the evaluation task. It can be omitted in the test run API and is inferred by the backend from the expression. Multiple variables can share the same source field.
  // 
  // example:
  // 
  // trace.output
  OriginField *string `json:"originField,omitempty" xml:"originField,omitempty"`
  // The extraction method. jsonpath indicates that values are retrieved from the JSON content of the field by using JSONPath. regex indicates that regular expression matching is performed on the full text of the field. If capturing groups are included, the first capturing group is retrieved. If no capturing groups are included, the entire matched segment is retrieved.
  // 
  // example:
  // 
  // jsonpath
  Type *string `json:"type,omitempty" xml:"type,omitempty"`
  // The extraction expression. The meaning is determined by type. If type is jsonpath, enter a JSONPath. You can write a relative path relative to originField (such as $.order.expected) or an absolute path starting from the root (such as $trace.output.order.expected). If type is regex, enter a regular expression. Note that backslashes must be escaped in JSON. The expression syntax is verified when saving. For regular expressions, RE2 compatibility is additionally verified. Syntax such as lookaheads, lookbehinds, backreferences, named groups, atomic groups, and possessive quantifiers is rejected.
  // 
  // example:
  // 
  // $.order.expected
  Expression *string `json:"expression,omitempty" xml:"expression,omitempty"`
}

func (s EvaluatorVariableExtractorMappingValue) String() string {
  return dara.Prettify(s)
}

func (s EvaluatorVariableExtractorMappingValue) GoString() string {
  return s.String()
}

func (s *EvaluatorVariableExtractorMappingValue) GetOriginField() *string  {
  return s.OriginField
}

func (s *EvaluatorVariableExtractorMappingValue) GetType() *string  {
  return s.Type
}

func (s *EvaluatorVariableExtractorMappingValue) GetExpression() *string  {
  return s.Expression
}

func (s *EvaluatorVariableExtractorMappingValue) SetOriginField(v string) *EvaluatorVariableExtractorMappingValue {
  s.OriginField = &v
  return s
}

func (s *EvaluatorVariableExtractorMappingValue) SetType(v string) *EvaluatorVariableExtractorMappingValue {
  s.Type = &v
  return s
}

func (s *EvaluatorVariableExtractorMappingValue) SetExpression(v string) *EvaluatorVariableExtractorMappingValue {
  s.Expression = &v
  return s
}

func (s *EvaluatorVariableExtractorMappingValue) Validate() error {
  return dara.Validate(s)
}

