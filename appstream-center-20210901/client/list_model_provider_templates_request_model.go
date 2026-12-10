// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelProviderTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentPlatform(v string) *ListModelProviderTemplatesRequest
	GetAgentPlatform() *string
	SetAgentProvider(v string) *ListModelProviderTemplatesRequest
	GetAgentProvider() *string
	SetBizType(v int32) *ListModelProviderTemplatesRequest
	GetBizType() *int32
	SetModelTemplateId(v string) *ListModelProviderTemplatesRequest
	GetModelTemplateId() *string
	SetPageNumber(v int32) *ListModelProviderTemplatesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListModelProviderTemplatesRequest
	GetPageSize() *int32
	SetProviderName(v string) *ListModelProviderTemplatesRequest
	GetProviderName() *string
	SetProviderTemplateIds(v []*string) *ListModelProviderTemplatesRequest
	GetProviderTemplateIds() []*string
	SetProviderTypes(v []*string) *ListModelProviderTemplatesRequest
	GetProviderTypes() []*string
}

type ListModelProviderTemplatesRequest struct {
	// The Agent platform.
	//
	// example:
	//
	// ENTERPRISE
	AgentPlatform *string `json:"AgentPlatform,omitempty" xml:"AgentPlatform,omitempty"`
	// The name of the Agent provider.
	//
	// This parameter is required.
	//
	// example:
	//
	// OpenClaw
	AgentProvider *string `json:"AgentProvider,omitempty" xml:"AgentProvider,omitempty"`
	// The business type. Not all business types are supported. Only specific BizType values are supported. Refer to the valid values for details.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	BizType *int32 `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The filter for the model group ID.
	//
	// example:
	//
	// mt-xxxx
	ModelTemplateId *string `json:"ModelTemplateId,omitempty" xml:"ModelTemplateId,omitempty"`
	// The page number. Pages start from 1. Entering 0 or 1 returns the same result.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The filter for the model provider name.
	//
	// example:
	//
	// bailian
	ProviderName *string `json:"ProviderName,omitempty" xml:"ProviderName,omitempty"`
	// The filter for the model provider template IDs.
	ProviderTemplateIds []*string `json:"ProviderTemplateIds,omitempty" xml:"ProviderTemplateIds,omitempty" type:"Repeated"`
	// Filters by provider type. Valid values: WuyingPlan, WuyingCredit, Managed, Custom, WuyingPreset, and WuyingRouting. The results match any of the selected types. If this parameter is not specified or is an empty array, no filtering by type is applied. If only WuyingPlan is selected and no filtering by model group or configuration ID is applied, only the latest matching configuration is displayed, and TotalCount is 0 or 1.
	//
	// example:
	//
	// ["Managed","Custom"]
	ProviderTypes []*string `json:"ProviderTypes,omitempty" xml:"ProviderTypes,omitempty" type:"Repeated"`
}

func (s ListModelProviderTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListModelProviderTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListModelProviderTemplatesRequest) GetAgentPlatform() *string {
	return s.AgentPlatform
}

func (s *ListModelProviderTemplatesRequest) GetAgentProvider() *string {
	return s.AgentProvider
}

func (s *ListModelProviderTemplatesRequest) GetBizType() *int32 {
	return s.BizType
}

func (s *ListModelProviderTemplatesRequest) GetModelTemplateId() *string {
	return s.ModelTemplateId
}

func (s *ListModelProviderTemplatesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListModelProviderTemplatesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListModelProviderTemplatesRequest) GetProviderName() *string {
	return s.ProviderName
}

func (s *ListModelProviderTemplatesRequest) GetProviderTemplateIds() []*string {
	return s.ProviderTemplateIds
}

func (s *ListModelProviderTemplatesRequest) GetProviderTypes() []*string {
	return s.ProviderTypes
}

func (s *ListModelProviderTemplatesRequest) SetAgentPlatform(v string) *ListModelProviderTemplatesRequest {
	s.AgentPlatform = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetAgentProvider(v string) *ListModelProviderTemplatesRequest {
	s.AgentProvider = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetBizType(v int32) *ListModelProviderTemplatesRequest {
	s.BizType = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetModelTemplateId(v string) *ListModelProviderTemplatesRequest {
	s.ModelTemplateId = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetPageNumber(v int32) *ListModelProviderTemplatesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetPageSize(v int32) *ListModelProviderTemplatesRequest {
	s.PageSize = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetProviderName(v string) *ListModelProviderTemplatesRequest {
	s.ProviderName = &v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetProviderTemplateIds(v []*string) *ListModelProviderTemplatesRequest {
	s.ProviderTemplateIds = v
	return s
}

func (s *ListModelProviderTemplatesRequest) SetProviderTypes(v []*string) *ListModelProviderTemplatesRequest {
	s.ProviderTypes = v
	return s
}

func (s *ListModelProviderTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
