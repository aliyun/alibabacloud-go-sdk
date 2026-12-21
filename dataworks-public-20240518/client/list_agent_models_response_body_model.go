// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentModelsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultModelId(v string) *ListAgentModelsResponseBody
	GetDefaultModelId() *string
	SetMaxResults(v int32) *ListAgentModelsResponseBody
	GetMaxResults() *int32
	SetModels(v []*ListAgentModelsResponseBodyModels) *ListAgentModelsResponseBody
	GetModels() []*ListAgentModelsResponseBodyModels
	SetNextToken(v string) *ListAgentModelsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAgentModelsResponseBody
	GetRequestId() *string
}

type ListAgentModelsResponseBody struct {
	// The recommended regular chat model available to the current caller in the current region. This recommendation is independent of the workspace\"s saved default model and the session\"s current model. The field is omitted if no regular chat model is available.
	//
	// example:
	//
	// qwen3.8-max
	DefaultModelId *string `json:"DefaultModelId,omitempty" xml:"DefaultModelId,omitempty"`
	// The actual maximum page size.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The chat and Fast candidate models on this page that are enabled and authorized for use.
	Models []*ListAgentModelsResponseBodyModels `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// The token for the next page. This field is omitted on the last page.
	//
	// example:
	//
	// cXdlbjMuOC1tYXg
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A0B455-286E-5169-8EEF-D81513AB28ED
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentModelsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentModelsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentModelsResponseBody) GetDefaultModelId() *string {
	return s.DefaultModelId
}

func (s *ListAgentModelsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentModelsResponseBody) GetModels() []*ListAgentModelsResponseBodyModels {
	return s.Models
}

func (s *ListAgentModelsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentModelsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentModelsResponseBody) SetDefaultModelId(v string) *ListAgentModelsResponseBody {
	s.DefaultModelId = &v
	return s
}

func (s *ListAgentModelsResponseBody) SetMaxResults(v int32) *ListAgentModelsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAgentModelsResponseBody) SetModels(v []*ListAgentModelsResponseBodyModels) *ListAgentModelsResponseBody {
	s.Models = v
	return s
}

func (s *ListAgentModelsResponseBody) SetNextToken(v string) *ListAgentModelsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAgentModelsResponseBody) SetRequestId(v string) *ListAgentModelsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentModelsResponseBody) Validate() error {
	if s.Models != nil {
		for _, item := range s.Models {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgentModelsResponseBodyModels struct {
	// The display name of the model.
	//
	// This parameter is required.
	//
	// example:
	//
	// Qwen3.8 Max
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The model\"s `isDefaultFastModel` Boolean value, taken directly from the current governance directory. The API does not infer a separate Fast model. This flag alone does not determine whether the model can be used in regular sessions.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	IsDefaultFastModel *bool `json:"IsDefaultFastModel,omitempty" xml:"IsDefaultFastModel,omitempty"`
	// The model identifier. You can specify a known valid model when creating a session without calling this operation first. The session API validates whether the model is available for use.
	//
	// This parameter is required.
	//
	// example:
	//
	// qwen3.8-max
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Reasoning capabilities for the current model, invocation protocol, and declared capabilities. When support is unknown, whether the model supports reasoning is unconfirmed.
	//
	// This parameter is required.
	Reasoning *ListAgentModelsResponseBodyModelsReasoning `json:"Reasoning,omitempty" xml:"Reasoning,omitempty" type:"Struct"`
}

func (s ListAgentModelsResponseBodyModels) String() string {
	return dara.Prettify(s)
}

func (s ListAgentModelsResponseBodyModels) GoString() string {
	return s.String()
}

func (s *ListAgentModelsResponseBodyModels) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListAgentModelsResponseBodyModels) GetIsDefaultFastModel() *bool {
	return s.IsDefaultFastModel
}

func (s *ListAgentModelsResponseBodyModels) GetModelId() *string {
	return s.ModelId
}

func (s *ListAgentModelsResponseBodyModels) GetReasoning() *ListAgentModelsResponseBodyModelsReasoning {
	return s.Reasoning
}

func (s *ListAgentModelsResponseBodyModels) SetDisplayName(v string) *ListAgentModelsResponseBodyModels {
	s.DisplayName = &v
	return s
}

func (s *ListAgentModelsResponseBodyModels) SetIsDefaultFastModel(v bool) *ListAgentModelsResponseBodyModels {
	s.IsDefaultFastModel = &v
	return s
}

func (s *ListAgentModelsResponseBodyModels) SetModelId(v string) *ListAgentModelsResponseBodyModels {
	s.ModelId = &v
	return s
}

func (s *ListAgentModelsResponseBodyModels) SetReasoning(v *ListAgentModelsResponseBodyModelsReasoning) *ListAgentModelsResponseBodyModels {
	s.Reasoning = v
	return s
}

func (s *ListAgentModelsResponseBodyModels) Validate() error {
	if s.Reasoning != nil {
		if err := s.Reasoning.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentModelsResponseBodyModelsReasoning struct {
	// This field is returned only when the capability is confirmed. A value of `true` means you can use `none` to disable reasoning. A value of `false` means reasoning cannot be disabled. If the field is omitted, the capability is undeclared.
	//
	// example:
	//
	// true
	CanDisable *bool `json:"CanDisable,omitempty" xml:"CanDisable,omitempty"`
	// The default reasoning effort level. This field is returned only when an authoritative declaration specifies a default level, and its value is one of the entries in `Efforts`. If the field is omitted, you cannot infer whether reasoning is disabled.
	//
	// example:
	//
	// medium
	DefaultEffort *string `json:"DefaultEffort,omitempty" xml:"DefaultEffort,omitempty"`
	// The reasoning effort levels supported by the current model. For models that support reasoning only as an on or off setting, the field may be omitted or returned as an empty array. The control values `none` and `default` are excluded from the effort levels.
	//
	// example:
	//
	// ["low","medium","xhigh"]
	Efforts []*string `json:"Efforts,omitempty" xml:"Efforts,omitempty" type:"Repeated"`
	// The capability confirmation status. A value of `known` means the capability is confirmed. A value of `unknown` means no authoritative declaration is available. In that case, the response returns only `Status` for the reasoning capability, leaving support and effort levels undetermined.
	//
	// This parameter is required.
	//
	// example:
	//
	// known
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the model supports reasoning. This field is returned when `Status` is `known`. A value of `false` means the model is confirmed to lack reasoning support. The field is omitted when `Status` is `unknown`.
	//
	// example:
	//
	// true
	Supported *bool `json:"Supported,omitempty" xml:"Supported,omitempty"`
}

func (s ListAgentModelsResponseBodyModelsReasoning) String() string {
	return dara.Prettify(s)
}

func (s ListAgentModelsResponseBodyModelsReasoning) GoString() string {
	return s.String()
}

func (s *ListAgentModelsResponseBodyModelsReasoning) GetCanDisable() *bool {
	return s.CanDisable
}

func (s *ListAgentModelsResponseBodyModelsReasoning) GetDefaultEffort() *string {
	return s.DefaultEffort
}

func (s *ListAgentModelsResponseBodyModelsReasoning) GetEfforts() []*string {
	return s.Efforts
}

func (s *ListAgentModelsResponseBodyModelsReasoning) GetStatus() *string {
	return s.Status
}

func (s *ListAgentModelsResponseBodyModelsReasoning) GetSupported() *bool {
	return s.Supported
}

func (s *ListAgentModelsResponseBodyModelsReasoning) SetCanDisable(v bool) *ListAgentModelsResponseBodyModelsReasoning {
	s.CanDisable = &v
	return s
}

func (s *ListAgentModelsResponseBodyModelsReasoning) SetDefaultEffort(v string) *ListAgentModelsResponseBodyModelsReasoning {
	s.DefaultEffort = &v
	return s
}

func (s *ListAgentModelsResponseBodyModelsReasoning) SetEfforts(v []*string) *ListAgentModelsResponseBodyModelsReasoning {
	s.Efforts = v
	return s
}

func (s *ListAgentModelsResponseBodyModelsReasoning) SetStatus(v string) *ListAgentModelsResponseBodyModelsReasoning {
	s.Status = &v
	return s
}

func (s *ListAgentModelsResponseBodyModelsReasoning) SetSupported(v bool) *ListAgentModelsResponseBodyModelsReasoning {
	s.Supported = &v
	return s
}

func (s *ListAgentModelsResponseBodyModelsReasoning) Validate() error {
	return dara.Validate(s)
}
