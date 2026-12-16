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
	// The recommended value for regular chat models available to the current caller and region. This is not the saved default model for the workspace, nor the current model for the session. This field is not returned when no regular models are available.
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
	// The authorized and enabled chat and Fast candidates on the current page.
	Models []*ListAgentModelsResponseBodyModels `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// This field is omitted on the last page.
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
	// The model display name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Qwen3.8 Max
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Returns the isDefaultFastModel Boolean value of the model in the current governance directory as is, without additionally inferring independent Fast models. This flag does not indicate that the model is exclusively for Fast use, nor does it indicate that it cannot be used for regular sessions.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	IsDefaultFastModel *bool `json:"IsDefaultFastModel,omitempty" xml:"IsDefaultFastModel,omitempty"`
	// The model identifier. You can directly specify a known valid model to create a session without calling this list first. The actual availability is subject to validation by the session API.
	//
	// This parameter is required.
	//
	// example:
	//
	// qwen3.8-max
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Returned based on the current model, invocation protocol, and capability declaration. Unknown does not mean unsupported.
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
	// Specifies whether thinking can be disabled. Returned only when this capability is confirmed. A value of true allows using none to disable thinking, and a value of false indicates that thinking cannot be disabled. Absence of this field indicates that it is undeclared and cannot be inferred as false.
	//
	// example:
	//
	// true
	CanDisable *bool `json:"CanDisable,omitempty" xml:"CanDisable,omitempty"`
	// Returned only when an authoritative default tier is declared, and the value must be one of the values in Efforts. Absence of this field does not mean that thinking is disabled.
	//
	// example:
	//
	// medium
	DefaultEffort *string `json:"DefaultEffort,omitempty" xml:"DefaultEffort,omitempty"`
	// Returns only the tiers actually supported by the current model. For models that are known to support thinking but can only toggle it on or off, this field can be omitted or return an empty array. none and default are control values, not depth tiers.
	//
	// example:
	//
	// ["low","medium","xhigh"]
	Efforts []*string `json:"Efforts,omitempty" xml:"Efforts,omitempty" type:"Repeated"`
	// A value of known indicates that the capability is confirmed. A value of unknown indicates that an authoritative declaration is currently missing. In this case, only Status is returned, and no inference is made about support or tiers.
	//
	// This parameter is required.
	//
	// example:
	//
	// known
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Specifies whether thinking is supported. Returned when the status is known. A value of false indicates that thinking is confirmed to be unsupported. This field is not returned when the status is unknown.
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
