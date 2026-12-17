// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOptimizationProjectResource interface {
	dara.Model
	String() string
	GoString() string
	SetAttributes(v map[string]interface{}) *OptimizationProjectResource
	GetAttributes() map[string]interface{}
	SetId(v string) *OptimizationProjectResource
	GetId() *string
	SetName(v string) *OptimizationProjectResource
	GetName() *string
	SetPurpose(v string) *OptimizationProjectResource
	GetPurpose() *string
	SetType(v string) *OptimizationProjectResource
	GetType() *string
}

type OptimizationProjectResource struct {
	// The additional information that varies by resource type and purpose. For example, the project property of a Logstore indicates the Simple Log Service project to which it belongs.
	Attributes map[string]interface{} `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// The identifier of the associated resource. For example, use this ID when querying evaluation tasks. Resources referenced only by name may not return an ID.
	//
	// example:
	//
	// eval-task-8b36f2e2b1f94f9c91ce7a4b0f6d9c25
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the associated resource. For example, use this name when querying datasets associated with the project. Resources referenced only by ID may not return a name.
	//
	// example:
	//
	// opt_dingtalk-qa_eval_default
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The purpose of the resource in the project. For evaluation tasks, defaultEvaluation indicates default evaluation, and customEvaluation indicates custom evaluation.
	//
	// example:
	//
	// defaultEvaluation
	Purpose *string `json:"purpose,omitempty" xml:"purpose,omitempty"`
	// The type of the associated resource. For example, Dataset indicates a dataset, and EvaluationTask indicates an evaluation task.
	//
	// example:
	//
	// EvaluationTask
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s OptimizationProjectResource) String() string {
	return dara.Prettify(s)
}

func (s OptimizationProjectResource) GoString() string {
	return s.String()
}

func (s *OptimizationProjectResource) GetAttributes() map[string]interface{} {
	return s.Attributes
}

func (s *OptimizationProjectResource) GetId() *string {
	return s.Id
}

func (s *OptimizationProjectResource) GetName() *string {
	return s.Name
}

func (s *OptimizationProjectResource) GetPurpose() *string {
	return s.Purpose
}

func (s *OptimizationProjectResource) GetType() *string {
	return s.Type
}

func (s *OptimizationProjectResource) SetAttributes(v map[string]interface{}) *OptimizationProjectResource {
	s.Attributes = v
	return s
}

func (s *OptimizationProjectResource) SetId(v string) *OptimizationProjectResource {
	s.Id = &v
	return s
}

func (s *OptimizationProjectResource) SetName(v string) *OptimizationProjectResource {
	s.Name = &v
	return s
}

func (s *OptimizationProjectResource) SetPurpose(v string) *OptimizationProjectResource {
	s.Purpose = &v
	return s
}

func (s *OptimizationProjectResource) SetType(v string) *OptimizationProjectResource {
	s.Type = &v
	return s
}

func (s *OptimizationProjectResource) Validate() error {
	return dara.Validate(s)
}
