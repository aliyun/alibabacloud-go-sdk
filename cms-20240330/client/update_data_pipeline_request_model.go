// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataPipelineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateDataPipelineRequest
	GetDescription() *string
	SetExpectedVersion(v int64) *UpdateDataPipelineRequest
	GetExpectedVersion() *int64
	SetKind(v string) *UpdateDataPipelineRequest
	GetKind() *string
	SetOutputs(v []*UpdateDataPipelineRequestOutputs) *UpdateDataPipelineRequest
	GetOutputs() []*UpdateDataPipelineRequestOutputs
	SetProcessors(v []*UpdateDataPipelineRequestProcessors) *UpdateDataPipelineRequest
	GetProcessors() []*UpdateDataPipelineRequestProcessors
	SetSinks(v []*UpdateDataPipelineRequestSinks) *UpdateDataPipelineRequest
	GetSinks() []*UpdateDataPipelineRequestSinks
	SetSource(v *UpdateDataPipelineRequestSource) *UpdateDataPipelineRequest
	GetSource() *UpdateDataPipelineRequestSource
}

type UpdateDataPipelineRequest struct {
	// The description of the pipeline.
	//
	// example:
	//
	// Export selected trace services to the target workspace.
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The expected version.
	//
	// example:
	//
	// 3
	ExpectedVersion *int64 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// The type of the pipeline.
	//
	// example:
	//
	// export
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The named outputs.
	Outputs []*UpdateDataPipelineRequestOutputs `json:"outputs,omitempty" xml:"outputs,omitempty" type:"Repeated"`
	// The common processors.
	Processors []*UpdateDataPipelineRequestProcessors `json:"processors,omitempty" xml:"processors,omitempty" type:"Repeated"`
	// The output destination.
	Sinks []*UpdateDataPipelineRequestSinks `json:"sinks,omitempty" xml:"sinks,omitempty" type:"Repeated"`
	// The data source.
	Source *UpdateDataPipelineRequestSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
}

func (s UpdateDataPipelineRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateDataPipelineRequest) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *UpdateDataPipelineRequest) GetKind() *string {
	return s.Kind
}

func (s *UpdateDataPipelineRequest) GetOutputs() []*UpdateDataPipelineRequestOutputs {
	return s.Outputs
}

func (s *UpdateDataPipelineRequest) GetProcessors() []*UpdateDataPipelineRequestProcessors {
	return s.Processors
}

func (s *UpdateDataPipelineRequest) GetSinks() []*UpdateDataPipelineRequestSinks {
	return s.Sinks
}

func (s *UpdateDataPipelineRequest) GetSource() *UpdateDataPipelineRequestSource {
	return s.Source
}

func (s *UpdateDataPipelineRequest) SetDescription(v string) *UpdateDataPipelineRequest {
	s.Description = &v
	return s
}

func (s *UpdateDataPipelineRequest) SetExpectedVersion(v int64) *UpdateDataPipelineRequest {
	s.ExpectedVersion = &v
	return s
}

func (s *UpdateDataPipelineRequest) SetKind(v string) *UpdateDataPipelineRequest {
	s.Kind = &v
	return s
}

func (s *UpdateDataPipelineRequest) SetOutputs(v []*UpdateDataPipelineRequestOutputs) *UpdateDataPipelineRequest {
	s.Outputs = v
	return s
}

func (s *UpdateDataPipelineRequest) SetProcessors(v []*UpdateDataPipelineRequestProcessors) *UpdateDataPipelineRequest {
	s.Processors = v
	return s
}

func (s *UpdateDataPipelineRequest) SetSinks(v []*UpdateDataPipelineRequestSinks) *UpdateDataPipelineRequest {
	s.Sinks = v
	return s
}

func (s *UpdateDataPipelineRequest) SetSource(v *UpdateDataPipelineRequestSource) *UpdateDataPipelineRequest {
	s.Source = v
	return s
}

func (s *UpdateDataPipelineRequest) Validate() error {
	if s.Outputs != nil {
		for _, item := range s.Outputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Processors != nil {
		for _, item := range s.Processors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Sinks != nil {
		for _, item := range s.Sinks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Source != nil {
		if err := s.Source.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestOutputs struct {
	// The output name.
	//
	// example:
	//
	// checkout_route
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The branch processors.
	Processors []*UpdateDataPipelineRequestOutputsProcessors `json:"processors,omitempty" xml:"processors,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputs) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputs) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputs) GetName() *string {
	return s.Name
}

func (s *UpdateDataPipelineRequestOutputs) GetProcessors() []*UpdateDataPipelineRequestOutputsProcessors {
	return s.Processors
}

func (s *UpdateDataPipelineRequestOutputs) SetName(v string) *UpdateDataPipelineRequestOutputs {
	s.Name = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputs) SetProcessors(v []*UpdateDataPipelineRequestOutputsProcessors) *UpdateDataPipelineRequestOutputs {
	s.Processors = v
	return s
}

func (s *UpdateDataPipelineRequestOutputs) Validate() error {
	if s.Processors != nil {
		for _, item := range s.Processors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateDataPipelineRequestOutputsProcessors struct {
	// The configuration of the processor.
	Config *UpdateDataPipelineRequestOutputsProcessorsConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The name of the processor.
	//
	// example:
	//
	// drop-health-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the processor.
	//
	// example:
	//
	// filter
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateDataPipelineRequestOutputsProcessors) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessors) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessors) GetConfig() *UpdateDataPipelineRequestOutputsProcessorsConfig {
	return s.Config
}

func (s *UpdateDataPipelineRequestOutputsProcessors) GetName() *string {
	return s.Name
}

func (s *UpdateDataPipelineRequestOutputsProcessors) GetType() *string {
	return s.Type
}

func (s *UpdateDataPipelineRequestOutputsProcessors) SetConfig(v *UpdateDataPipelineRequestOutputsProcessorsConfig) *UpdateDataPipelineRequestOutputsProcessors {
	s.Config = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessors) SetName(v string) *UpdateDataPipelineRequestOutputsProcessors {
	s.Name = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessors) SetType(v string) *UpdateDataPipelineRequestOutputsProcessors {
	s.Type = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessors) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestOutputsProcessorsConfig struct {
	// The list of applications.
	Applications []*string `json:"applications,omitempty" xml:"applications,omitempty" type:"Repeated"`
	// The list of field assignments.
	Assignments []*UpdateDataPipelineRequestOutputsProcessorsConfigAssignments `json:"assignments,omitempty" xml:"assignments,omitempty" type:"Repeated"`
	// The filter expression.
	//
	// example:
	//
	// attributes["http.route"] != "/health"
	Expression *string `json:"expression,omitempty" xml:"expression,omitempty"`
	// The list of fields.
	Fields []*string `json:"fields,omitempty" xml:"fields,omitempty" type:"Repeated"`
	// The extended parameters.
	//
	// example:
	//
	// {"vendor":"example"}
	Parameters map[string]interface{} `json:"parameters,omitempty" xml:"parameters,omitempty"`
	// The list of field projections.
	Projections []*UpdateDataPipelineRequestOutputsProcessorsConfigProjections `json:"projections,omitempty" xml:"projections,omitempty" type:"Repeated"`
	// The list of data masking rules.
	Rules []*UpdateDataPipelineRequestOutputsProcessorsConfigRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	// The scope of pipeline processing.
	Scope *UpdateDataPipelineRequestOutputsProcessorsConfigScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
	// The SPL script.
	//
	// example:
	//
	// 	- | extend latency_ms = duration / 1000000
	Script *string `json:"script,omitempty" xml:"script,omitempty"`
	// The service selector.
	Selector *UpdateDataPipelineRequestOutputsProcessorsConfigSelector `json:"selector,omitempty" xml:"selector,omitempty" type:"Struct"`
	// The processing target.
	Target *UpdateDataPipelineRequestOutputsProcessorsConfigTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfig) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetApplications() []*string {
	return s.Applications
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetAssignments() []*UpdateDataPipelineRequestOutputsProcessorsConfigAssignments {
	return s.Assignments
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetExpression() *string {
	return s.Expression
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetFields() []*string {
	return s.Fields
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetParameters() map[string]interface{} {
	return s.Parameters
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetProjections() []*UpdateDataPipelineRequestOutputsProcessorsConfigProjections {
	return s.Projections
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetRules() []*UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	return s.Rules
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetScope() *UpdateDataPipelineRequestOutputsProcessorsConfigScope {
	return s.Scope
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetScript() *string {
	return s.Script
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetSelector() *UpdateDataPipelineRequestOutputsProcessorsConfigSelector {
	return s.Selector
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) GetTarget() *UpdateDataPipelineRequestOutputsProcessorsConfigTarget {
	return s.Target
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetApplications(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Applications = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetAssignments(v []*UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Assignments = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetExpression(v string) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Expression = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetFields(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Fields = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetParameters(v map[string]interface{}) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Parameters = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetProjections(v []*UpdateDataPipelineRequestOutputsProcessorsConfigProjections) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Projections = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetRules(v []*UpdateDataPipelineRequestOutputsProcessorsConfigRules) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Rules = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetScope(v *UpdateDataPipelineRequestOutputsProcessorsConfigScope) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Scope = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetScript(v string) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Script = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetSelector(v *UpdateDataPipelineRequestOutputsProcessorsConfigSelector) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Selector = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) SetTarget(v *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) *UpdateDataPipelineRequestOutputsProcessorsConfig {
	s.Target = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfig) Validate() error {
	if s.Assignments != nil {
		for _, item := range s.Assignments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Projections != nil {
		for _, item := range s.Projections {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	if s.Selector != nil {
		if err := s.Selector.Validate(); err != nil {
			return err
		}
	}
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestOutputsProcessorsConfigAssignments struct {
	// The assignment expression.
	//
	// example:
	//
	// duration / 1000000.0
	Expression *string `json:"expression,omitempty" xml:"expression,omitempty"`
	// The output field.
	//
	// example:
	//
	// latency_ms
	Field *string `json:"field,omitempty" xml:"field,omitempty"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) GetExpression() *string {
	return s.Expression
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) GetField() *string {
	return s.Field
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) SetExpression(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments {
	s.Expression = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) SetField(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments {
	s.Field = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigAssignments) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigProjections struct {
	// The source field.
	//
	// example:
	//
	// serviceName
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The target field.
	//
	// example:
	//
	// service
	Target *string `json:"target,omitempty" xml:"target,omitempty"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigProjections) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigProjections) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigProjections) GetSource() *string {
	return s.Source
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigProjections) GetTarget() *string {
	return s.Target
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigProjections) SetSource(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigProjections {
	s.Source = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigProjections) SetTarget(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigProjections {
	s.Target = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigProjections) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigRules struct {
	// The length of the retained prefix.
	//
	// example:
	//
	// 2
	KeepPrefix *int32 `json:"keepPrefix,omitempty" xml:"keepPrefix,omitempty"`
	// The length of the retained suffix.
	//
	// example:
	//
	// 2
	KeepSuffix *int32 `json:"keepSuffix,omitempty" xml:"keepSuffix,omitempty"`
	// The sensitive keywords.
	Keys []*string `json:"keys,omitempty" xml:"keys,omitempty" type:"Repeated"`
	// The mask character.
	//
	// example:
	//
	// #
	MaskChar *string `json:"maskChar,omitempty" xml:"maskChar,omitempty"`
	// The data masking mode.
	//
	// example:
	//
	// keyword
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The built-in sensitive data types.
	Types []*string `json:"types,omitempty" xml:"types,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigRules) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) GetKeepPrefix() *int32 {
	return s.KeepPrefix
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) GetKeepSuffix() *int32 {
	return s.KeepSuffix
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) GetKeys() []*string {
	return s.Keys
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) GetMaskChar() *string {
	return s.MaskChar
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) GetMode() *string {
	return s.Mode
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) GetTypes() []*string {
	return s.Types
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) SetKeepPrefix(v int32) *UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	s.KeepPrefix = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) SetKeepSuffix(v int32) *UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	s.KeepSuffix = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) SetKeys(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	s.Keys = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) SetMaskChar(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	s.MaskChar = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) SetMode(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	s.Mode = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) SetTypes(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigRules {
	s.Types = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigRules) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigScope struct {
	// The additional field conditions.
	Conditions []*UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions `json:"conditions,omitempty" xml:"conditions,omitempty" type:"Repeated"`
	// The scope of the metric name.
	MetricName *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName `json:"metricName,omitempty" xml:"metricName,omitempty" type:"Struct"`
	// The service name scope.
	ServiceName *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName `json:"serviceName,omitempty" xml:"serviceName,omitempty" type:"Struct"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScope) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScope) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) GetConditions() []*UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions {
	return s.Conditions
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) GetMetricName() *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName {
	return s.MetricName
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) GetServiceName() *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName {
	return s.ServiceName
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) SetConditions(v []*UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) *UpdateDataPipelineRequestOutputsProcessorsConfigScope {
	s.Conditions = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) SetMetricName(v *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) *UpdateDataPipelineRequestOutputsProcessorsConfigScope {
	s.MetricName = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) SetServiceName(v *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) *UpdateDataPipelineRequestOutputsProcessorsConfigScope {
	s.ServiceName = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScope) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MetricName != nil {
		if err := s.MetricName.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceName != nil {
		if err := s.ServiceName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions struct {
	// The field reference.
	Field *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField `json:"field,omitempty" xml:"field,omitempty" type:"Struct"`
	// The match type.
	//
	// example:
	//
	// EXACT
	MatchType *string `json:"matchType,omitempty" xml:"matchType,omitempty"`
	// The match values.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) GetField() *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField {
	return s.Field
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) GetValues() []*string {
	return s.Values
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) SetField(v *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions {
	s.Field = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) SetMatchType(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions {
	s.MatchType = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) SetValues(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions {
	s.Values = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditions) Validate() error {
	if s.Field != nil {
		if err := s.Field.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField struct {
	// The JSON object container.
	//
	// example:
	//
	// attributes
	Container *string `json:"container,omitempty" xml:"container,omitempty"`
	// The reference data type.
	//
	// example:
	//
	// field
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The field or dimension name.
	//
	// example:
	//
	// name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The JSON literal key path.
	Path []*string `json:"path,omitempty" xml:"path,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) GetContainer() *string {
	return s.Container
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) GetKind() *string {
	return s.Kind
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) GetName() *string {
	return s.Name
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) GetPath() []*string {
	return s.Path
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) SetContainer(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField {
	s.Container = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) SetKind(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField {
	s.Kind = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) SetName(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField {
	s.Name = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) SetPath(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField {
	s.Path = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeConditionsField) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName struct {
	// The match type.
	//
	// example:
	//
	// EXACT
	MatchType *string `json:"matchType,omitempty" xml:"matchType,omitempty"`
	// The metric name.
	//
	// example:
	//
	// ["http_requests_total"]
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) GetValues() []*string {
	return s.Values
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) SetMatchType(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName {
	s.MatchType = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) SetValues(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName {
	s.Values = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeMetricName) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName struct {
	// The match type.
	//
	// example:
	//
	// GLOB
	MatchType *string `json:"matchType,omitempty" xml:"matchType,omitempty"`
	// The match values.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) GetValues() []*string {
	return s.Values
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) SetMatchType(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName {
	s.MatchType = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) SetValues(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName {
	s.Values = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigScopeServiceName) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigSelector struct {
	// The list of service names.
	//
	// example:
	//
	// ["checkout-*","order-service"]
	ServiceNames []*string `json:"serviceNames,omitempty" xml:"serviceNames,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigSelector) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigSelector) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigSelector) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigSelector) SetServiceNames(v []*string) *UpdateDataPipelineRequestOutputsProcessorsConfigSelector {
	s.ServiceNames = v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigSelector) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestOutputsProcessorsConfigTarget struct {
	// The LicenseKey of the target workspace. Specify this parameter together with the userId parameter. If omitted, the system configures the credentials for the same account.
	//
	// example:
	//
	// target-license-key
	LicenseKey *string `json:"licenseKey,omitempty" xml:"licenseKey,omitempty"`
	// The region where the target workspace is located. If omitted or left empty, the region of the current task is used.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The UID of the target account. Specify this parameter and the licenseKey parameter when you export data across accounts. Omit this parameter when you export data within the same account.
	//
	// example:
	//
	// 1234567890123456
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The target workspace.
	//
	// example:
	//
	// target-checkout-ws
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigTarget) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestOutputsProcessorsConfigTarget) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) GetLicenseKey() *string {
	return s.LicenseKey
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) GetUserId() *string {
	return s.UserId
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) SetLicenseKey(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigTarget {
	s.LicenseKey = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) SetRegionId(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigTarget {
	s.RegionId = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) SetUserId(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigTarget {
	s.UserId = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) SetWorkspace(v string) *UpdateDataPipelineRequestOutputsProcessorsConfigTarget {
	s.Workspace = &v
	return s
}

func (s *UpdateDataPipelineRequestOutputsProcessorsConfigTarget) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessors struct {
	// The configuration of the processor.
	Config *UpdateDataPipelineRequestProcessorsConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The name of the processor.
	//
	// example:
	//
	// drop-health-check
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the processor.
	//
	// example:
	//
	// filter
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateDataPipelineRequestProcessors) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessors) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessors) GetConfig() *UpdateDataPipelineRequestProcessorsConfig {
	return s.Config
}

func (s *UpdateDataPipelineRequestProcessors) GetName() *string {
	return s.Name
}

func (s *UpdateDataPipelineRequestProcessors) GetType() *string {
	return s.Type
}

func (s *UpdateDataPipelineRequestProcessors) SetConfig(v *UpdateDataPipelineRequestProcessorsConfig) *UpdateDataPipelineRequestProcessors {
	s.Config = v
	return s
}

func (s *UpdateDataPipelineRequestProcessors) SetName(v string) *UpdateDataPipelineRequestProcessors {
	s.Name = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessors) SetType(v string) *UpdateDataPipelineRequestProcessors {
	s.Type = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessors) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestProcessorsConfig struct {
	// The list of applications.
	Applications []*string `json:"applications,omitempty" xml:"applications,omitempty" type:"Repeated"`
	// The list of field assignments.
	Assignments []*UpdateDataPipelineRequestProcessorsConfigAssignments `json:"assignments,omitempty" xml:"assignments,omitempty" type:"Repeated"`
	// The filter expression.
	//
	// example:
	//
	// attributes["http.route"] != "/health"
	Expression *string `json:"expression,omitempty" xml:"expression,omitempty"`
	// The list of fields.
	Fields []*string `json:"fields,omitempty" xml:"fields,omitempty" type:"Repeated"`
	// The extended parameters.
	//
	// example:
	//
	// {"vendor":"example"}
	Parameters map[string]interface{} `json:"parameters,omitempty" xml:"parameters,omitempty"`
	// The list of field projections.
	Projections []*UpdateDataPipelineRequestProcessorsConfigProjections `json:"projections,omitempty" xml:"projections,omitempty" type:"Repeated"`
	// The list of data masking rules.
	Rules []*UpdateDataPipelineRequestProcessorsConfigRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	// The effective scope of pipeline processing.
	Scope *UpdateDataPipelineRequestProcessorsConfigScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
	// The SPL script.
	//
	// example:
	//
	// 	- | extend latency_ms = duration / 1000000
	Script *string `json:"script,omitempty" xml:"script,omitempty"`
	// The service selector.
	Selector *UpdateDataPipelineRequestProcessorsConfigSelector `json:"selector,omitempty" xml:"selector,omitempty" type:"Struct"`
	// The processing target.
	Target *UpdateDataPipelineRequestProcessorsConfigTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
}

func (s UpdateDataPipelineRequestProcessorsConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfig) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetApplications() []*string {
	return s.Applications
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetAssignments() []*UpdateDataPipelineRequestProcessorsConfigAssignments {
	return s.Assignments
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetExpression() *string {
	return s.Expression
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetFields() []*string {
	return s.Fields
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetParameters() map[string]interface{} {
	return s.Parameters
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetProjections() []*UpdateDataPipelineRequestProcessorsConfigProjections {
	return s.Projections
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetRules() []*UpdateDataPipelineRequestProcessorsConfigRules {
	return s.Rules
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetScope() *UpdateDataPipelineRequestProcessorsConfigScope {
	return s.Scope
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetScript() *string {
	return s.Script
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetSelector() *UpdateDataPipelineRequestProcessorsConfigSelector {
	return s.Selector
}

func (s *UpdateDataPipelineRequestProcessorsConfig) GetTarget() *UpdateDataPipelineRequestProcessorsConfigTarget {
	return s.Target
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetApplications(v []*string) *UpdateDataPipelineRequestProcessorsConfig {
	s.Applications = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetAssignments(v []*UpdateDataPipelineRequestProcessorsConfigAssignments) *UpdateDataPipelineRequestProcessorsConfig {
	s.Assignments = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetExpression(v string) *UpdateDataPipelineRequestProcessorsConfig {
	s.Expression = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetFields(v []*string) *UpdateDataPipelineRequestProcessorsConfig {
	s.Fields = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetParameters(v map[string]interface{}) *UpdateDataPipelineRequestProcessorsConfig {
	s.Parameters = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetProjections(v []*UpdateDataPipelineRequestProcessorsConfigProjections) *UpdateDataPipelineRequestProcessorsConfig {
	s.Projections = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetRules(v []*UpdateDataPipelineRequestProcessorsConfigRules) *UpdateDataPipelineRequestProcessorsConfig {
	s.Rules = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetScope(v *UpdateDataPipelineRequestProcessorsConfigScope) *UpdateDataPipelineRequestProcessorsConfig {
	s.Scope = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetScript(v string) *UpdateDataPipelineRequestProcessorsConfig {
	s.Script = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetSelector(v *UpdateDataPipelineRequestProcessorsConfigSelector) *UpdateDataPipelineRequestProcessorsConfig {
	s.Selector = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) SetTarget(v *UpdateDataPipelineRequestProcessorsConfigTarget) *UpdateDataPipelineRequestProcessorsConfig {
	s.Target = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfig) Validate() error {
	if s.Assignments != nil {
		for _, item := range s.Assignments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Projections != nil {
		for _, item := range s.Projections {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	if s.Selector != nil {
		if err := s.Selector.Validate(); err != nil {
			return err
		}
	}
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestProcessorsConfigAssignments struct {
	// The assignment expression.
	//
	// example:
	//
	// duration / 1000000.0
	Expression *string `json:"expression,omitempty" xml:"expression,omitempty"`
	// The output field.
	//
	// example:
	//
	// latency_ms
	Field *string `json:"field,omitempty" xml:"field,omitempty"`
}

func (s UpdateDataPipelineRequestProcessorsConfigAssignments) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigAssignments) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigAssignments) GetExpression() *string {
	return s.Expression
}

func (s *UpdateDataPipelineRequestProcessorsConfigAssignments) GetField() *string {
	return s.Field
}

func (s *UpdateDataPipelineRequestProcessorsConfigAssignments) SetExpression(v string) *UpdateDataPipelineRequestProcessorsConfigAssignments {
	s.Expression = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigAssignments) SetField(v string) *UpdateDataPipelineRequestProcessorsConfigAssignments {
	s.Field = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigAssignments) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigProjections struct {
	// The source field.
	//
	// example:
	//
	// serviceName
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The target field.
	//
	// example:
	//
	// service
	Target *string `json:"target,omitempty" xml:"target,omitempty"`
}

func (s UpdateDataPipelineRequestProcessorsConfigProjections) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigProjections) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigProjections) GetSource() *string {
	return s.Source
}

func (s *UpdateDataPipelineRequestProcessorsConfigProjections) GetTarget() *string {
	return s.Target
}

func (s *UpdateDataPipelineRequestProcessorsConfigProjections) SetSource(v string) *UpdateDataPipelineRequestProcessorsConfigProjections {
	s.Source = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigProjections) SetTarget(v string) *UpdateDataPipelineRequestProcessorsConfigProjections {
	s.Target = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigProjections) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigRules struct {
	// The length of the retained prefix.
	//
	// example:
	//
	// 2
	KeepPrefix *int32 `json:"keepPrefix,omitempty" xml:"keepPrefix,omitempty"`
	// The length of the retained suffix.
	//
	// example:
	//
	// 2
	KeepSuffix *int32 `json:"keepSuffix,omitempty" xml:"keepSuffix,omitempty"`
	// The sensitive keywords.
	Keys []*string `json:"keys,omitempty" xml:"keys,omitempty" type:"Repeated"`
	// The mask character.
	//
	// example:
	//
	// #
	MaskChar *string `json:"maskChar,omitempty" xml:"maskChar,omitempty"`
	// The data masking mode.
	//
	// example:
	//
	// keyword
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The built-in sensitive data types.
	Types []*string `json:"types,omitempty" xml:"types,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestProcessorsConfigRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigRules) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) GetKeepPrefix() *int32 {
	return s.KeepPrefix
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) GetKeepSuffix() *int32 {
	return s.KeepSuffix
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) GetKeys() []*string {
	return s.Keys
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) GetMaskChar() *string {
	return s.MaskChar
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) GetMode() *string {
	return s.Mode
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) GetTypes() []*string {
	return s.Types
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) SetKeepPrefix(v int32) *UpdateDataPipelineRequestProcessorsConfigRules {
	s.KeepPrefix = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) SetKeepSuffix(v int32) *UpdateDataPipelineRequestProcessorsConfigRules {
	s.KeepSuffix = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) SetKeys(v []*string) *UpdateDataPipelineRequestProcessorsConfigRules {
	s.Keys = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) SetMaskChar(v string) *UpdateDataPipelineRequestProcessorsConfigRules {
	s.MaskChar = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) SetMode(v string) *UpdateDataPipelineRequestProcessorsConfigRules {
	s.Mode = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) SetTypes(v []*string) *UpdateDataPipelineRequestProcessorsConfigRules {
	s.Types = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigRules) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigScope struct {
	// The additional field conditions.
	Conditions []*UpdateDataPipelineRequestProcessorsConfigScopeConditions `json:"conditions,omitempty" xml:"conditions,omitempty" type:"Repeated"`
	// The scope of the metric name.
	MetricName *UpdateDataPipelineRequestProcessorsConfigScopeMetricName `json:"metricName,omitempty" xml:"metricName,omitempty" type:"Struct"`
	// The service name scope.
	ServiceName *UpdateDataPipelineRequestProcessorsConfigScopeServiceName `json:"serviceName,omitempty" xml:"serviceName,omitempty" type:"Struct"`
}

func (s UpdateDataPipelineRequestProcessorsConfigScope) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigScope) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) GetConditions() []*UpdateDataPipelineRequestProcessorsConfigScopeConditions {
	return s.Conditions
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) GetMetricName() *UpdateDataPipelineRequestProcessorsConfigScopeMetricName {
	return s.MetricName
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) GetServiceName() *UpdateDataPipelineRequestProcessorsConfigScopeServiceName {
	return s.ServiceName
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) SetConditions(v []*UpdateDataPipelineRequestProcessorsConfigScopeConditions) *UpdateDataPipelineRequestProcessorsConfigScope {
	s.Conditions = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) SetMetricName(v *UpdateDataPipelineRequestProcessorsConfigScopeMetricName) *UpdateDataPipelineRequestProcessorsConfigScope {
	s.MetricName = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) SetServiceName(v *UpdateDataPipelineRequestProcessorsConfigScopeServiceName) *UpdateDataPipelineRequestProcessorsConfigScope {
	s.ServiceName = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScope) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MetricName != nil {
		if err := s.MetricName.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceName != nil {
		if err := s.ServiceName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestProcessorsConfigScopeConditions struct {
	// The field reference.
	Field *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField `json:"field,omitempty" xml:"field,omitempty" type:"Struct"`
	// The match type.
	//
	// example:
	//
	// GLOB
	MatchType *string `json:"matchType,omitempty" xml:"matchType,omitempty"`
	// The match values.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeConditions) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeConditions) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) GetField() *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField {
	return s.Field
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) GetValues() []*string {
	return s.Values
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) SetField(v *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) *UpdateDataPipelineRequestProcessorsConfigScopeConditions {
	s.Field = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) SetMatchType(v string) *UpdateDataPipelineRequestProcessorsConfigScopeConditions {
	s.MatchType = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) SetValues(v []*string) *UpdateDataPipelineRequestProcessorsConfigScopeConditions {
	s.Values = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditions) Validate() error {
	if s.Field != nil {
		if err := s.Field.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestProcessorsConfigScopeConditionsField struct {
	// The JSON object container.
	//
	// example:
	//
	// {}
	Container *string `json:"container,omitempty" xml:"container,omitempty"`
	// The reference data type.
	//
	// example:
	//
	// field
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The field or dimension name.
	//
	// example:
	//
	// serviceName
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The JSON literal key path.
	Path []*string `json:"path,omitempty" xml:"path,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) GetContainer() *string {
	return s.Container
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) GetKind() *string {
	return s.Kind
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) GetName() *string {
	return s.Name
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) GetPath() []*string {
	return s.Path
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) SetContainer(v string) *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField {
	s.Container = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) SetKind(v string) *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField {
	s.Kind = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) SetName(v string) *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField {
	s.Name = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) SetPath(v []*string) *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField {
	s.Path = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeConditionsField) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigScopeMetricName struct {
	// The match type.
	//
	// example:
	//
	// EXACT
	MatchType *string `json:"matchType,omitempty" xml:"matchType,omitempty"`
	// The metric name.
	//
	// example:
	//
	// ["http_requests_total"]
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeMetricName) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeMetricName) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeMetricName) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeMetricName) GetValues() []*string {
	return s.Values
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeMetricName) SetMatchType(v string) *UpdateDataPipelineRequestProcessorsConfigScopeMetricName {
	s.MatchType = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeMetricName) SetValues(v []*string) *UpdateDataPipelineRequestProcessorsConfigScopeMetricName {
	s.Values = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeMetricName) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigScopeServiceName struct {
	// The match type.
	//
	// example:
	//
	// EXACT
	MatchType *string `json:"matchType,omitempty" xml:"matchType,omitempty"`
	// The match values.
	Values []*string `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeServiceName) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigScopeServiceName) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeServiceName) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeServiceName) GetValues() []*string {
	return s.Values
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeServiceName) SetMatchType(v string) *UpdateDataPipelineRequestProcessorsConfigScopeServiceName {
	s.MatchType = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeServiceName) SetValues(v []*string) *UpdateDataPipelineRequestProcessorsConfigScopeServiceName {
	s.Values = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigScopeServiceName) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigSelector struct {
	// The list of service names.
	//
	// example:
	//
	// ["checkout-*","order-service"]
	ServiceNames []*string `json:"serviceNames,omitempty" xml:"serviceNames,omitempty" type:"Repeated"`
}

func (s UpdateDataPipelineRequestProcessorsConfigSelector) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigSelector) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigSelector) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *UpdateDataPipelineRequestProcessorsConfigSelector) SetServiceNames(v []*string) *UpdateDataPipelineRequestProcessorsConfigSelector {
	s.ServiceNames = v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigSelector) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestProcessorsConfigTarget struct {
	// The LicenseKey of the target workspace. Specify this parameter together with the userId parameter. If omitted, the system configures the credentials for the same account.
	//
	// example:
	//
	// target-license-key
	LicenseKey *string `json:"licenseKey,omitempty" xml:"licenseKey,omitempty"`
	// The region where the target workspace is located. If omitted or left empty, the region of the current task is used.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The UID of the target account. Specify this parameter and the licenseKey parameter when you export data across accounts. Omit this parameter when you export data within the same account.
	//
	// example:
	//
	// 1234567890123456
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The target workspace.
	//
	// example:
	//
	// target-checkout-ws
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateDataPipelineRequestProcessorsConfigTarget) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestProcessorsConfigTarget) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) GetLicenseKey() *string {
	return s.LicenseKey
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) GetUserId() *string {
	return s.UserId
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) SetLicenseKey(v string) *UpdateDataPipelineRequestProcessorsConfigTarget {
	s.LicenseKey = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) SetRegionId(v string) *UpdateDataPipelineRequestProcessorsConfigTarget {
	s.RegionId = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) SetUserId(v string) *UpdateDataPipelineRequestProcessorsConfigTarget {
	s.UserId = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) SetWorkspace(v string) *UpdateDataPipelineRequestProcessorsConfigTarget {
	s.Workspace = &v
	return s
}

func (s *UpdateDataPipelineRequestProcessorsConfigTarget) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestSinks struct {
	// The list of datasets.
	Datasets []*string `json:"datasets,omitempty" xml:"datasets,omitempty" type:"Repeated"`
	// SLS Logstore
	//
	// example:
	//
	// error-spans
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the output destination.
	//
	// example:
	//
	// error-archive
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// SLS Project
	//
	// example:
	//
	// customer-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The type of the output destination.
	//
	// example:
	//
	// logstore
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateDataPipelineRequestSinks) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestSinks) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestSinks) GetDatasets() []*string {
	return s.Datasets
}

func (s *UpdateDataPipelineRequestSinks) GetLogstore() *string {
	return s.Logstore
}

func (s *UpdateDataPipelineRequestSinks) GetName() *string {
	return s.Name
}

func (s *UpdateDataPipelineRequestSinks) GetProject() *string {
	return s.Project
}

func (s *UpdateDataPipelineRequestSinks) GetType() *string {
	return s.Type
}

func (s *UpdateDataPipelineRequestSinks) SetDatasets(v []*string) *UpdateDataPipelineRequestSinks {
	s.Datasets = v
	return s
}

func (s *UpdateDataPipelineRequestSinks) SetLogstore(v string) *UpdateDataPipelineRequestSinks {
	s.Logstore = &v
	return s
}

func (s *UpdateDataPipelineRequestSinks) SetName(v string) *UpdateDataPipelineRequestSinks {
	s.Name = &v
	return s
}

func (s *UpdateDataPipelineRequestSinks) SetProject(v string) *UpdateDataPipelineRequestSinks {
	s.Project = &v
	return s
}

func (s *UpdateDataPipelineRequestSinks) SetType(v string) *UpdateDataPipelineRequestSinks {
	s.Type = &v
	return s
}

func (s *UpdateDataPipelineRequestSinks) Validate() error {
	return dara.Validate(s)
}

type UpdateDataPipelineRequestSource struct {
	// The datasource config.
	Config *UpdateDataPipelineRequestSourceConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The type of the data source.
	//
	// example:
	//
	// traces-default
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateDataPipelineRequestSource) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestSource) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestSource) GetConfig() *UpdateDataPipelineRequestSourceConfig {
	return s.Config
}

func (s *UpdateDataPipelineRequestSource) GetType() *string {
	return s.Type
}

func (s *UpdateDataPipelineRequestSource) SetConfig(v *UpdateDataPipelineRequestSourceConfig) *UpdateDataPipelineRequestSource {
	s.Config = v
	return s
}

func (s *UpdateDataPipelineRequestSource) SetType(v string) *UpdateDataPipelineRequestSource {
	s.Type = &v
	return s
}

func (s *UpdateDataPipelineRequestSource) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestSourceConfig struct {
	// The run mode.
	//
	// example:
	//
	// continuous
	RunMode *string `json:"runMode,omitempty" xml:"runMode,omitempty"`
	// The read start point.
	//
	// example:
	//
	// latest
	StartFrom *string `json:"startFrom,omitempty" xml:"startFrom,omitempty"`
	// The backfill time range.
	TimeRange *UpdateDataPipelineRequestSourceConfigTimeRange `json:"timeRange,omitempty" xml:"timeRange,omitempty" type:"Struct"`
}

func (s UpdateDataPipelineRequestSourceConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestSourceConfig) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestSourceConfig) GetRunMode() *string {
	return s.RunMode
}

func (s *UpdateDataPipelineRequestSourceConfig) GetStartFrom() *string {
	return s.StartFrom
}

func (s *UpdateDataPipelineRequestSourceConfig) GetTimeRange() *UpdateDataPipelineRequestSourceConfigTimeRange {
	return s.TimeRange
}

func (s *UpdateDataPipelineRequestSourceConfig) SetRunMode(v string) *UpdateDataPipelineRequestSourceConfig {
	s.RunMode = &v
	return s
}

func (s *UpdateDataPipelineRequestSourceConfig) SetStartFrom(v string) *UpdateDataPipelineRequestSourceConfig {
	s.StartFrom = &v
	return s
}

func (s *UpdateDataPipelineRequestSourceConfig) SetTimeRange(v *UpdateDataPipelineRequestSourceConfigTimeRange) *UpdateDataPipelineRequestSourceConfig {
	s.TimeRange = v
	return s
}

func (s *UpdateDataPipelineRequestSourceConfig) Validate() error {
	if s.TimeRange != nil {
		if err := s.TimeRange.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataPipelineRequestSourceConfigTimeRange struct {
	// The start time.
	//
	// example:
	//
	// 1722844800
	From *int64 `json:"from,omitempty" xml:"from,omitempty"`
	// The end time.
	//
	// example:
	//
	// 1722848400
	To *int64 `json:"to,omitempty" xml:"to,omitempty"`
}

func (s UpdateDataPipelineRequestSourceConfigTimeRange) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataPipelineRequestSourceConfigTimeRange) GoString() string {
	return s.String()
}

func (s *UpdateDataPipelineRequestSourceConfigTimeRange) GetFrom() *int64 {
	return s.From
}

func (s *UpdateDataPipelineRequestSourceConfigTimeRange) GetTo() *int64 {
	return s.To
}

func (s *UpdateDataPipelineRequestSourceConfigTimeRange) SetFrom(v int64) *UpdateDataPipelineRequestSourceConfigTimeRange {
	s.From = &v
	return s
}

func (s *UpdateDataPipelineRequestSourceConfigTimeRange) SetTo(v int64) *UpdateDataPipelineRequestSourceConfigTimeRange {
	s.To = &v
	return s
}

func (s *UpdateDataPipelineRequestSourceConfigTimeRange) Validate() error {
	return dara.Validate(s)
}
