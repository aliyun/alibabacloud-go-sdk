// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReflectEntityPortraitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDimension(v string) *ReflectEntityPortraitRequest
	GetDimension() *string
	SetMaxTokens(v int32) *ReflectEntityPortraitRequest
	GetMaxTokens() *int32
	SetQuestion(v string) *ReflectEntityPortraitRequest
	GetQuestion() *string
	SetResponseSchema(v map[string]interface{}) *ReflectEntityPortraitRequest
	GetResponseSchema() map[string]interface{}
}

type ReflectEntityPortraitRequest struct {
	// Specifies the cognitive dimension for inference. Only one dimension can be specified. Valid values: user_input, infrastructure, compute, workload, delivery, dependency, security, resilience, and observability.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The maximum number of tokens for the answer. Default value: 3000.
	//
	// example:
	//
	// 3000
	MaxTokens *int32 `json:"maxTokens,omitempty" xml:"maxTokens,omitempty"`
	// The question for inference.
	//
	// This parameter is required.
	//
	// example:
	//
	// What is the auto scaling policy for the node pool of this cluster?
	Question *string `json:"question,omitempty" xml:"question,omitempty"`
	// The JSON Schema that the answer is required to conform to.
	//
	// example:
	//
	// {"type":"object","properties":{"summary":{"type":"string"}}}
	ResponseSchema map[string]interface{} `json:"responseSchema,omitempty" xml:"responseSchema,omitempty"`
}

func (s ReflectEntityPortraitRequest) String() string {
	return dara.Prettify(s)
}

func (s ReflectEntityPortraitRequest) GoString() string {
	return s.String()
}

func (s *ReflectEntityPortraitRequest) GetDimension() *string {
	return s.Dimension
}

func (s *ReflectEntityPortraitRequest) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *ReflectEntityPortraitRequest) GetQuestion() *string {
	return s.Question
}

func (s *ReflectEntityPortraitRequest) GetResponseSchema() map[string]interface{} {
	return s.ResponseSchema
}

func (s *ReflectEntityPortraitRequest) SetDimension(v string) *ReflectEntityPortraitRequest {
	s.Dimension = &v
	return s
}

func (s *ReflectEntityPortraitRequest) SetMaxTokens(v int32) *ReflectEntityPortraitRequest {
	s.MaxTokens = &v
	return s
}

func (s *ReflectEntityPortraitRequest) SetQuestion(v string) *ReflectEntityPortraitRequest {
	s.Question = &v
	return s
}

func (s *ReflectEntityPortraitRequest) SetResponseSchema(v map[string]interface{}) *ReflectEntityPortraitRequest {
	s.ResponseSchema = v
	return s
}

func (s *ReflectEntityPortraitRequest) Validate() error {
	return dara.Validate(s)
}
