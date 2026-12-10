// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentPlatform(v string) *ListModelTemplatesRequest
	GetAgentPlatform() *string
	SetAgentPlatformList(v []*string) *ListModelTemplatesRequest
	GetAgentPlatformList() []*string
	SetAgentProvider(v string) *ListModelTemplatesRequest
	GetAgentProvider() *string
	SetAgentProviderList(v []*string) *ListModelTemplatesRequest
	GetAgentProviderList() []*string
	SetBizType(v int32) *ListModelTemplatesRequest
	GetBizType() *int32
	SetHasModel(v bool) *ListModelTemplatesRequest
	GetHasModel() *bool
	SetIncludeSystemDefaultGroup(v bool) *ListModelTemplatesRequest
	GetIncludeSystemDefaultGroup() *bool
	SetLanguage(v string) *ListModelTemplatesRequest
	GetLanguage() *string
	SetModelTemplateIdList(v []*string) *ListModelTemplatesRequest
	GetModelTemplateIdList() []*string
	SetName(v string) *ListModelTemplatesRequest
	GetName() *string
	SetPageNumber(v int32) *ListModelTemplatesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListModelTemplatesRequest
	GetPageSize() *int32
	SetRefScope(v string) *ListModelTemplatesRequest
	GetRefScope() *string
	SetSource(v string) *ListModelTemplatesRequest
	GetSource() *string
}

type ListModelTemplatesRequest struct {
	// The agent platform.
	//
	// example:
	//
	// ENTERPRISE_AGENTIC_COMPUTER
	AgentPlatform *string `json:"AgentPlatform,omitempty" xml:"AgentPlatform,omitempty"`
	// The list of agent platforms. This parameter supports Common. If both AgentPlatform and this list are specified, AgentPlatform takes precedence and this list is ignored. If no platform filter is specified, ENTERPRISE is used by default, and you must explicitly include COMMON to query Common model groups. If you also filter by provider, set the value to Common.
	//
	// example:
	//
	// ["ENTERPRISE"]
	AgentPlatformList []*string `json:"AgentPlatformList,omitempty" xml:"AgentPlatformList,omitempty" type:"Repeated"`
	// The name of the agent provider.
	//
	// example:
	//
	// OpenClaw
	AgentProvider *string `json:"AgentProvider,omitempty" xml:"AgentProvider,omitempty"`
	// The list of agent providers. This parameter supports Common. If both AgentProvider and this list are specified, AgentProvider takes precedence and this list is ignored. You must explicitly include COMMON in the platform filter when querying Common model groups.
	//
	// example:
	//
	// ["OpenClaw"]
	AgentProviderList []*string `json:"AgentProviderList,omitempty" xml:"AgentProviderList,omitempty" type:"Repeated"`
	// The business type.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	BizType *int32 `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// Specifies whether a model is configured in the group.
	//
	// example:
	//
	// true
	HasModel *bool `json:"HasModel,omitempty" xml:"HasModel,omitempty"`
	// Specifies whether to include the system default group when querying User in the Enterprise and Commercial Edition COMMON or Common authorization list. Default value: false. Matched default groups are ranked after all tenant-created groups.
	//
	// example:
	//
	// true
	IncludeSystemDefaultGroup *bool `json:"IncludeSystemDefaultGroup,omitempty" xml:"IncludeSystemDefaultGroup,omitempty"`
	// The display language for the names and descriptions of system default groups. This parameter is also used for name-based searches. Valid values: zh-CN, en-US, ja-JP, and zh-TW. If this parameter is not specified or an unsupported value is provided, Simplified Chinese is used.
	//
	// example:
	//
	// en-US
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The list of template group IDs to filter.
	ModelTemplateIdList []*string `json:"ModelTemplateIdList,omitempty" xml:"ModelTemplateIdList,omitempty" type:"Repeated"`
	// The name of the model group. Fuzzy match is supported.
	//
	// example:
	//
	// coding-openai
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The page number. Pages start from 1. Specifying 0 or 1 returns the same result.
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
	// The authorization scope filter. Valid values: ALL_USER, USER_MIXED, and RESOURCE_MIXED in strict uppercase. Case variants and unknown values return an InvalidParameter error. If this parameter is not specified, no filtering is applied. Unlike the create and update operations, RESOURCE_MIXED is allowed in filter scenarios to filter non-Common model groups.
	//
	// example:
	//
	// ALL_USER
	RefScope *string `json:"RefScope,omitempty" xml:"RefScope,omitempty"`
	// The template source filter. Valid values: User for tenant-created templates (default if not specified) and System for system-preset templates.
	//
	// example:
	//
	// User
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s ListModelTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListModelTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListModelTemplatesRequest) GetAgentPlatform() *string {
	return s.AgentPlatform
}

func (s *ListModelTemplatesRequest) GetAgentPlatformList() []*string {
	return s.AgentPlatformList
}

func (s *ListModelTemplatesRequest) GetAgentProvider() *string {
	return s.AgentProvider
}

func (s *ListModelTemplatesRequest) GetAgentProviderList() []*string {
	return s.AgentProviderList
}

func (s *ListModelTemplatesRequest) GetBizType() *int32 {
	return s.BizType
}

func (s *ListModelTemplatesRequest) GetHasModel() *bool {
	return s.HasModel
}

func (s *ListModelTemplatesRequest) GetIncludeSystemDefaultGroup() *bool {
	return s.IncludeSystemDefaultGroup
}

func (s *ListModelTemplatesRequest) GetLanguage() *string {
	return s.Language
}

func (s *ListModelTemplatesRequest) GetModelTemplateIdList() []*string {
	return s.ModelTemplateIdList
}

func (s *ListModelTemplatesRequest) GetName() *string {
	return s.Name
}

func (s *ListModelTemplatesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListModelTemplatesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListModelTemplatesRequest) GetRefScope() *string {
	return s.RefScope
}

func (s *ListModelTemplatesRequest) GetSource() *string {
	return s.Source
}

func (s *ListModelTemplatesRequest) SetAgentPlatform(v string) *ListModelTemplatesRequest {
	s.AgentPlatform = &v
	return s
}

func (s *ListModelTemplatesRequest) SetAgentPlatformList(v []*string) *ListModelTemplatesRequest {
	s.AgentPlatformList = v
	return s
}

func (s *ListModelTemplatesRequest) SetAgentProvider(v string) *ListModelTemplatesRequest {
	s.AgentProvider = &v
	return s
}

func (s *ListModelTemplatesRequest) SetAgentProviderList(v []*string) *ListModelTemplatesRequest {
	s.AgentProviderList = v
	return s
}

func (s *ListModelTemplatesRequest) SetBizType(v int32) *ListModelTemplatesRequest {
	s.BizType = &v
	return s
}

func (s *ListModelTemplatesRequest) SetHasModel(v bool) *ListModelTemplatesRequest {
	s.HasModel = &v
	return s
}

func (s *ListModelTemplatesRequest) SetIncludeSystemDefaultGroup(v bool) *ListModelTemplatesRequest {
	s.IncludeSystemDefaultGroup = &v
	return s
}

func (s *ListModelTemplatesRequest) SetLanguage(v string) *ListModelTemplatesRequest {
	s.Language = &v
	return s
}

func (s *ListModelTemplatesRequest) SetModelTemplateIdList(v []*string) *ListModelTemplatesRequest {
	s.ModelTemplateIdList = v
	return s
}

func (s *ListModelTemplatesRequest) SetName(v string) *ListModelTemplatesRequest {
	s.Name = &v
	return s
}

func (s *ListModelTemplatesRequest) SetPageNumber(v int32) *ListModelTemplatesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListModelTemplatesRequest) SetPageSize(v int32) *ListModelTemplatesRequest {
	s.PageSize = &v
	return s
}

func (s *ListModelTemplatesRequest) SetRefScope(v string) *ListModelTemplatesRequest {
	s.RefScope = &v
	return s
}

func (s *ListModelTemplatesRequest) SetSource(v string) *ListModelTemplatesRequest {
	s.Source = &v
	return s
}

func (s *ListModelTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
