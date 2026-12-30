// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAiModelSourceModelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAvailablePaths(v []*UpdateAiModelSourceModelRequestAvailablePaths) *UpdateAiModelSourceModelRequest
	GetAvailablePaths() []*UpdateAiModelSourceModelRequestAvailablePaths
	SetCredit(v *UpdateAiModelSourceModelRequestCredit) *UpdateAiModelSourceModelRequest
	GetCredit() *UpdateAiModelSourceModelRequestCredit
	SetEndpointSchemaVersion(v int32) *UpdateAiModelSourceModelRequest
	GetEndpointSchemaVersion() *int32
	SetExpectedEndpointBasis(v string) *UpdateAiModelSourceModelRequest
	GetExpectedEndpointBasis() *string
	SetExpectedVersion(v int64) *UpdateAiModelSourceModelRequest
	GetExpectedVersion() *int64
	SetFeatures(v map[string]interface{}) *UpdateAiModelSourceModelRequest
	GetFeatures() map[string]interface{}
	SetMeta(v *UpdateAiModelSourceModelRequestMeta) *UpdateAiModelSourceModelRequest
	GetMeta() *UpdateAiModelSourceModelRequestMeta
	SetModelName(v string) *UpdateAiModelSourceModelRequest
	GetModelName() *string
}

type UpdateAiModelSourceModelRequest struct {
	// The protocols and invocation paths supported by the model.
	AvailablePaths []*UpdateAiModelSourceModelRequestAvailablePaths `json:"availablePaths,omitempty" xml:"availablePaths,omitempty" type:"Repeated"`
	// The credit pricing configuration for the model.
	Credit *UpdateAiModelSourceModelRequestCredit `json:"credit,omitempty" xml:"credit,omitempty" type:"Struct"`
	// The endpoint declaration version. If omitted or set to 1, the original rules are used. If set to 2, the confirmed invocation method is used.
	//
	// example:
	//
	// 2
	EndpointSchemaVersion *int32 `json:"endpointSchemaVersion,omitempty" xml:"endpointSchemaVersion,omitempty"`
	// The confirmation basis returned in the preview after binding the model source. Submit this together with the complete endpoint list when using the new declaration version.
	//
	// example:
	//
	// c3a9ef417bd28e6081f502db7a3649eaf2b804cd93a16f7e48d5b03cb7926ef1
	ExpectedEndpointBasis *string `json:"expectedEndpointBasis,omitempty" xml:"expectedEndpointBasis,omitempty"`
	// The expected object version. Use the version returned by the most recent query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ExpectedVersion *int64 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// The set of capabilities declared by the model. The key is the capability name, and the value indicates whether the capability is supported.
	//
	// example:
	//
	// {"nativeStreaming":true}
	Features map[string]interface{} `json:"features,omitempty" xml:"features,omitempty"`
	// The token limits and input and output modality information of the model.
	Meta *UpdateAiModelSourceModelRequestMeta `json:"meta,omitempty" xml:"meta,omitempty" type:"Struct"`
	// The actual model name used by the upstream service.
	//
	// example:
	//
	// qwen-plus
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
}

func (s UpdateAiModelSourceModelRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAiModelSourceModelRequest) GoString() string {
	return s.String()
}

func (s *UpdateAiModelSourceModelRequest) GetAvailablePaths() []*UpdateAiModelSourceModelRequestAvailablePaths {
	return s.AvailablePaths
}

func (s *UpdateAiModelSourceModelRequest) GetCredit() *UpdateAiModelSourceModelRequestCredit {
	return s.Credit
}

func (s *UpdateAiModelSourceModelRequest) GetEndpointSchemaVersion() *int32 {
	return s.EndpointSchemaVersion
}

func (s *UpdateAiModelSourceModelRequest) GetExpectedEndpointBasis() *string {
	return s.ExpectedEndpointBasis
}

func (s *UpdateAiModelSourceModelRequest) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *UpdateAiModelSourceModelRequest) GetFeatures() map[string]interface{} {
	return s.Features
}

func (s *UpdateAiModelSourceModelRequest) GetMeta() *UpdateAiModelSourceModelRequestMeta {
	return s.Meta
}

func (s *UpdateAiModelSourceModelRequest) GetModelName() *string {
	return s.ModelName
}

func (s *UpdateAiModelSourceModelRequest) SetAvailablePaths(v []*UpdateAiModelSourceModelRequestAvailablePaths) *UpdateAiModelSourceModelRequest {
	s.AvailablePaths = v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetCredit(v *UpdateAiModelSourceModelRequestCredit) *UpdateAiModelSourceModelRequest {
	s.Credit = v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetEndpointSchemaVersion(v int32) *UpdateAiModelSourceModelRequest {
	s.EndpointSchemaVersion = &v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetExpectedEndpointBasis(v string) *UpdateAiModelSourceModelRequest {
	s.ExpectedEndpointBasis = &v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetExpectedVersion(v int64) *UpdateAiModelSourceModelRequest {
	s.ExpectedVersion = &v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetFeatures(v map[string]interface{}) *UpdateAiModelSourceModelRequest {
	s.Features = v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetMeta(v *UpdateAiModelSourceModelRequestMeta) *UpdateAiModelSourceModelRequest {
	s.Meta = v
	return s
}

func (s *UpdateAiModelSourceModelRequest) SetModelName(v string) *UpdateAiModelSourceModelRequest {
	s.ModelName = &v
	return s
}

func (s *UpdateAiModelSourceModelRequest) Validate() error {
	if s.AvailablePaths != nil {
		for _, item := range s.AvailablePaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Credit != nil {
		if err := s.Credit.Validate(); err != nil {
			return err
		}
	}
	if s.Meta != nil {
		if err := s.Meta.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAiModelSourceModelRequestAvailablePaths struct {
	// Specify /v1/chat/completions only when converting to the new Messages format.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The invocation path of the model.
	//
	// example:
	//
	// /v1/chat/completions
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The protocol type used by the invocation path.
	//
	// example:
	//
	// OpenAI/v1
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateAiModelSourceModelRequestAvailablePaths) String() string {
	return dara.Prettify(s)
}

func (s UpdateAiModelSourceModelRequestAvailablePaths) GoString() string {
	return s.String()
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) GetPath() *string {
	return s.Path
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) GetType() *string {
	return s.Type
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) SetConvertTo(v string) *UpdateAiModelSourceModelRequestAvailablePaths {
	s.ConvertTo = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) SetPath(v string) *UpdateAiModelSourceModelRequestAvailablePaths {
	s.Path = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) SetType(v string) *UpdateAiModelSourceModelRequestAvailablePaths {
	s.Type = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestAvailablePaths) Validate() error {
	return dara.Validate(s)
}

type UpdateAiModelSourceModelRequestCredit struct {
	// The number of credits per million cached input tokens. This must be a non-negative number. A value of 0 indicates that the cached input is free of charge.
	//
	// example:
	//
	// 0.1
	CacheCost *float32 `json:"cacheCost,omitempty" xml:"cacheCost,omitempty"`
	// The number of credits per million input tokens. This must be a non-negative number. A value of 0 indicates that the input is free of charge.
	//
	// example:
	//
	// 1
	InputCost *float32 `json:"inputCost,omitempty" xml:"inputCost,omitempty"`
	// The number of credits per million output tokens. This must be a non-negative number. A value of 0 indicates that the output is free of charge.
	//
	// example:
	//
	// 2
	OutputCost *float32 `json:"outputCost,omitempty" xml:"outputCost,omitempty"`
	// The pricing method. Valid values: fixed (fixed credit pricing).
	//
	// example:
	//
	// fixed
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateAiModelSourceModelRequestCredit) String() string {
	return dara.Prettify(s)
}

func (s UpdateAiModelSourceModelRequestCredit) GoString() string {
	return s.String()
}

func (s *UpdateAiModelSourceModelRequestCredit) GetCacheCost() *float32 {
	return s.CacheCost
}

func (s *UpdateAiModelSourceModelRequestCredit) GetInputCost() *float32 {
	return s.InputCost
}

func (s *UpdateAiModelSourceModelRequestCredit) GetOutputCost() *float32 {
	return s.OutputCost
}

func (s *UpdateAiModelSourceModelRequestCredit) GetType() *string {
	return s.Type
}

func (s *UpdateAiModelSourceModelRequestCredit) SetCacheCost(v float32) *UpdateAiModelSourceModelRequestCredit {
	s.CacheCost = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestCredit) SetInputCost(v float32) *UpdateAiModelSourceModelRequestCredit {
	s.InputCost = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestCredit) SetOutputCost(v float32) *UpdateAiModelSourceModelRequestCredit {
	s.OutputCost = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestCredit) SetType(v string) *UpdateAiModelSourceModelRequestCredit {
	s.Type = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestCredit) Validate() error {
	return dara.Validate(s)
}

type UpdateAiModelSourceModelRequestMeta struct {
	// The maximum number of input tokens supported by the model.
	//
	// example:
	//
	// 32768
	MaxInputTokens *int64 `json:"maxInputTokens,omitempty" xml:"maxInputTokens,omitempty"`
	// The maximum number of output tokens supported by the model.
	//
	// example:
	//
	// 8192
	MaxOutputTokens *int64 `json:"maxOutputTokens,omitempty" xml:"maxOutputTokens,omitempty"`
	// The maximum number of context tokens supported by the model.
	//
	// example:
	//
	// 40960
	MaxTokens *int64 `json:"maxTokens,omitempty" xml:"maxTokens,omitempty"`
	// The custom metering rules for out-of-catalog models. Both mediaTemplate and usageWeights must be configured.
	MediaMetering *UpdateAiModelSourceModelRequestMetaMediaMetering `json:"mediaMetering,omitempty" xml:"mediaMetering,omitempty" type:"Struct"`
	// The standard model name from the same provider reused for out-of-catalog models. Use this together with usageWeights. Omit this for standard models.
	//
	// example:
	//
	// wan2.7-image-pro
	MediaTemplate *string `json:"mediaTemplate,omitempty" xml:"mediaTemplate,omitempty"`
	// The input modalities supported by the model.
	SupportedInputModalities []*string `json:"supportedInputModalities,omitempty" xml:"supportedInputModalities,omitempty" type:"Repeated"`
	// The output modalities supported by the model.
	SupportedOutputModalities []*string `json:"supportedOutputModalities,omitempty" xml:"supportedOutputModalities,omitempty" type:"Repeated"`
	// The itemized unit prices. The key is the metric name or "metric name:tier", and the value is an integer from 0 to 1000000000000, in millionths of a credit.
	//
	// example:
	//
	// {"output_images":500000}
	UsageWeights map[string]*int64 `json:"usageWeights,omitempty" xml:"usageWeights,omitempty"`
}

func (s UpdateAiModelSourceModelRequestMeta) String() string {
	return dara.Prettify(s)
}

func (s UpdateAiModelSourceModelRequestMeta) GoString() string {
	return s.String()
}

func (s *UpdateAiModelSourceModelRequestMeta) GetMaxInputTokens() *int64 {
	return s.MaxInputTokens
}

func (s *UpdateAiModelSourceModelRequestMeta) GetMaxOutputTokens() *int64 {
	return s.MaxOutputTokens
}

func (s *UpdateAiModelSourceModelRequestMeta) GetMaxTokens() *int64 {
	return s.MaxTokens
}

func (s *UpdateAiModelSourceModelRequestMeta) GetMediaMetering() *UpdateAiModelSourceModelRequestMetaMediaMetering {
	return s.MediaMetering
}

func (s *UpdateAiModelSourceModelRequestMeta) GetMediaTemplate() *string {
	return s.MediaTemplate
}

func (s *UpdateAiModelSourceModelRequestMeta) GetSupportedInputModalities() []*string {
	return s.SupportedInputModalities
}

func (s *UpdateAiModelSourceModelRequestMeta) GetSupportedOutputModalities() []*string {
	return s.SupportedOutputModalities
}

func (s *UpdateAiModelSourceModelRequestMeta) GetUsageWeights() map[string]*int64 {
	return s.UsageWeights
}

func (s *UpdateAiModelSourceModelRequestMeta) SetMaxInputTokens(v int64) *UpdateAiModelSourceModelRequestMeta {
	s.MaxInputTokens = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetMaxOutputTokens(v int64) *UpdateAiModelSourceModelRequestMeta {
	s.MaxOutputTokens = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetMaxTokens(v int64) *UpdateAiModelSourceModelRequestMeta {
	s.MaxTokens = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetMediaMetering(v *UpdateAiModelSourceModelRequestMetaMediaMetering) *UpdateAiModelSourceModelRequestMeta {
	s.MediaMetering = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetMediaTemplate(v string) *UpdateAiModelSourceModelRequestMeta {
	s.MediaTemplate = &v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetSupportedInputModalities(v []*string) *UpdateAiModelSourceModelRequestMeta {
	s.SupportedInputModalities = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetSupportedOutputModalities(v []*string) *UpdateAiModelSourceModelRequestMeta {
	s.SupportedOutputModalities = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) SetUsageWeights(v map[string]*int64) *UpdateAiModelSourceModelRequestMeta {
	s.UsageWeights = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMeta) Validate() error {
	if s.MediaMetering != nil {
		if err := s.MediaMetering.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAiModelSourceModelRequestMetaMediaMetering struct {
	// The display name for each metering metric. The key must match the metric name in dimensions.
	//
	// example:
	//
	// {"pages":"页数"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// Submit a JSON object and retain the original field names and nested structure of the rules. strategy specifies the reservation method. dimensions defines the actual usage actual and the on-demand estimated usage estimate by metric. For fixed reservation, use fixed_micros, in millionths of a credit.
	//
	// example:
	//
	// {"strategy":"fixed","fixed_micros":1000000,"dimensions":{"pages":{"actual":{"op":"count","path":"output.pages"}}}}
	Program map[string]interface{} `json:"program,omitempty" xml:"program,omitempty"`
	// The custom pricing tiers. Omit this if there are no tiers.
	Tiers []*string `json:"tiers,omitempty" xml:"tiers,omitempty" type:"Repeated"`
	// The pricing unit for each metering metric. The key must match the metric name in dimensions.
	//
	// example:
	//
	// {"pages":"页"}
	Units map[string]*string `json:"units,omitempty" xml:"units,omitempty"`
}

func (s UpdateAiModelSourceModelRequestMetaMediaMetering) String() string {
	return dara.Prettify(s)
}

func (s UpdateAiModelSourceModelRequestMetaMediaMetering) GoString() string {
	return s.String()
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) GetLabels() map[string]*string {
	return s.Labels
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) GetProgram() map[string]interface{} {
	return s.Program
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) GetTiers() []*string {
	return s.Tiers
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) GetUnits() map[string]*string {
	return s.Units
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) SetLabels(v map[string]*string) *UpdateAiModelSourceModelRequestMetaMediaMetering {
	s.Labels = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) SetProgram(v map[string]interface{}) *UpdateAiModelSourceModelRequestMetaMediaMetering {
	s.Program = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) SetTiers(v []*string) *UpdateAiModelSourceModelRequestMetaMediaMetering {
	s.Tiers = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) SetUnits(v map[string]*string) *UpdateAiModelSourceModelRequestMetaMediaMetering {
	s.Units = v
	return s
}

func (s *UpdateAiModelSourceModelRequestMetaMediaMetering) Validate() error {
	return dara.Validate(s)
}
