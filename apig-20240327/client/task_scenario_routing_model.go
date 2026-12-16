// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTaskScenarioRouting interface {
	dara.Model
	String() string
	GoString() string
	SetFallbackModel(v *TaskScenarioRoutingFallbackModel) *TaskScenarioRouting
	GetFallbackModel() *TaskScenarioRoutingFallbackModel
	SetScenarios(v []*TaskScenarioRoutingScenarios) *TaskScenarioRouting
	GetScenarios() []*TaskScenarioRoutingScenarios
}

type TaskScenarioRouting struct {
	// The fallback model. This field is required when routing by task scenario. The system automatically binds it to the internal other option.
	FallbackModel *TaskScenarioRoutingFallbackModel `json:"fallbackModel,omitempty" xml:"fallbackModel,omitempty" type:"Struct"`
	// The custom categories for task scenario-based routing. Specify 1 to 10 categories.
	Scenarios []*TaskScenarioRoutingScenarios `json:"scenarios,omitempty" xml:"scenarios,omitempty" type:"Repeated"`
}

func (s TaskScenarioRouting) String() string {
	return dara.Prettify(s)
}

func (s TaskScenarioRouting) GoString() string {
	return s.String()
}

func (s *TaskScenarioRouting) GetFallbackModel() *TaskScenarioRoutingFallbackModel {
	return s.FallbackModel
}

func (s *TaskScenarioRouting) GetScenarios() []*TaskScenarioRoutingScenarios {
	return s.Scenarios
}

func (s *TaskScenarioRouting) SetFallbackModel(v *TaskScenarioRoutingFallbackModel) *TaskScenarioRouting {
	s.FallbackModel = v
	return s
}

func (s *TaskScenarioRouting) SetScenarios(v []*TaskScenarioRoutingScenarios) *TaskScenarioRouting {
	s.Scenarios = v
	return s
}

func (s *TaskScenarioRouting) Validate() error {
	if s.FallbackModel != nil {
		if err := s.FallbackModel.Validate(); err != nil {
			return err
		}
	}
	if s.Scenarios != nil {
		for _, item := range s.Scenarios {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TaskScenarioRoutingFallbackModel struct {
	// The model name. This field is required when a target is specified. For Bring Your Own Key (BYOK), enter the model name in the service. For system targets, enter the systemModelName from the catalog.
	//
	// example:
	//
	// system/qwen-economy
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The provider. For system targets, set this parameter to aigw-system-default and specify the system alias in modelName. The alias is resolved to the actual execution model during publishing. Specify either this parameter or serviceId.
	//
	// example:
	//
	// aigw-system-default
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
	// The ID of the AI service to which the BYOK model belongs. Specify either this parameter or provider.
	//
	// example:
	//
	// svc-0123456789abcdef0123
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s TaskScenarioRoutingFallbackModel) String() string {
	return dara.Prettify(s)
}

func (s TaskScenarioRoutingFallbackModel) GoString() string {
	return s.String()
}

func (s *TaskScenarioRoutingFallbackModel) GetModelName() *string {
	return s.ModelName
}

func (s *TaskScenarioRoutingFallbackModel) GetProvider() *string {
	return s.Provider
}

func (s *TaskScenarioRoutingFallbackModel) GetServiceId() *string {
	return s.ServiceId
}

func (s *TaskScenarioRoutingFallbackModel) SetModelName(v string) *TaskScenarioRoutingFallbackModel {
	s.ModelName = &v
	return s
}

func (s *TaskScenarioRoutingFallbackModel) SetProvider(v string) *TaskScenarioRoutingFallbackModel {
	s.Provider = &v
	return s
}

func (s *TaskScenarioRoutingFallbackModel) SetServiceId(v string) *TaskScenarioRoutingFallbackModel {
	s.ServiceId = &v
	return s
}

func (s *TaskScenarioRoutingFallbackModel) Validate() error {
	return dara.Validate(s)
}

type TaskScenarioRoutingScenarios struct {
	// The category code. This field is required. The code must be 1 to 20 characters in length and cannot be the reserved value other.
	//
	// example:
	//
	// refund
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The category description. This field is required. The description must be 1 to 100 characters in length.
	//
	// example:
	//
	// Apply for a refund, return items, or check refund progress
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The target execution model bound to the custom category. This field is required.
	Target *TaskScenarioRoutingScenariosTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
}

func (s TaskScenarioRoutingScenarios) String() string {
	return dara.Prettify(s)
}

func (s TaskScenarioRoutingScenarios) GoString() string {
	return s.String()
}

func (s *TaskScenarioRoutingScenarios) GetCode() *string {
	return s.Code
}

func (s *TaskScenarioRoutingScenarios) GetDescription() *string {
	return s.Description
}

func (s *TaskScenarioRoutingScenarios) GetTarget() *TaskScenarioRoutingScenariosTarget {
	return s.Target
}

func (s *TaskScenarioRoutingScenarios) SetCode(v string) *TaskScenarioRoutingScenarios {
	s.Code = &v
	return s
}

func (s *TaskScenarioRoutingScenarios) SetDescription(v string) *TaskScenarioRoutingScenarios {
	s.Description = &v
	return s
}

func (s *TaskScenarioRoutingScenarios) SetTarget(v *TaskScenarioRoutingScenariosTarget) *TaskScenarioRoutingScenarios {
	s.Target = v
	return s
}

func (s *TaskScenarioRoutingScenarios) Validate() error {
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TaskScenarioRoutingScenariosTarget struct {
	// The model name. This field is required when a target is specified. For Bring Your Own Key (BYOK), enter the model name in the service. For system targets, enter the systemModelName from the catalog.
	//
	// example:
	//
	// system/qwen-economy
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The provider. For system targets, set this parameter to aigw-system-default and specify the system alias in modelName. The alias is resolved to the actual execution model during publishing. Specify either this parameter or serviceId.
	//
	// example:
	//
	// aigw-system-default
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
	// The ID of the AI service to which the BYOK model belongs. Specify either this parameter or provider.
	//
	// example:
	//
	// svc-0123456789abcdef0123
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s TaskScenarioRoutingScenariosTarget) String() string {
	return dara.Prettify(s)
}

func (s TaskScenarioRoutingScenariosTarget) GoString() string {
	return s.String()
}

func (s *TaskScenarioRoutingScenariosTarget) GetModelName() *string {
	return s.ModelName
}

func (s *TaskScenarioRoutingScenariosTarget) GetProvider() *string {
	return s.Provider
}

func (s *TaskScenarioRoutingScenariosTarget) GetServiceId() *string {
	return s.ServiceId
}

func (s *TaskScenarioRoutingScenariosTarget) SetModelName(v string) *TaskScenarioRoutingScenariosTarget {
	s.ModelName = &v
	return s
}

func (s *TaskScenarioRoutingScenariosTarget) SetProvider(v string) *TaskScenarioRoutingScenariosTarget {
	s.Provider = &v
	return s
}

func (s *TaskScenarioRoutingScenariosTarget) SetServiceId(v string) *TaskScenarioRoutingScenariosTarget {
	s.ServiceId = &v
	return s
}

func (s *TaskScenarioRoutingScenariosTarget) Validate() error {
	return dara.Validate(s)
}
