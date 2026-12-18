// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSinkLingqueKnowledgeBaseParameters interface {
	dara.Model
	String() string
	GoString() string
	SetAgentKey(v string) *SinkLingqueKnowledgeBaseParameters
	GetAgentKey() *string
	SetCategoryId(v int64) *SinkLingqueKnowledgeBaseParameters
	GetCategoryId() *int64
	SetConfig(v string) *SinkLingqueKnowledgeBaseParameters
	GetConfig() *string
	SetEndDate(v string) *SinkLingqueKnowledgeBaseParameters
	GetEndDate() *string
	SetRoleName(v string) *SinkLingqueKnowledgeBaseParameters
	GetRoleName() *string
	SetStartDate(v string) *SinkLingqueKnowledgeBaseParameters
	GetStartDate() *string
	SetTagIds(v []*int64) *SinkLingqueKnowledgeBaseParameters
	GetTagIds() []*int64
}

type SinkLingqueKnowledgeBaseParameters struct {
	// The AgentKey of the Chatbot workspace, used to identify the workspace to which the target knowledge base belongs. You must obtain the AgentKey after your account is added to the whitelist by Chatbot. You can view the AgentKey in the Chatbot console.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1a2b3c4d5e6f****
	AgentKey *string `json:"AgentKey,omitempty" xml:"AgentKey,omitempty"`
	// The category ID of the Chatbot knowledge base. The category must belong to the workspace specified by AgentKey. You can view the category ID in the Chatbot console. If the category ID does not exist or belongs to a different workspace, the Cat.NotFound.CatNotFound error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The document parsing and chunking configuration. This is a JSON string that follows the same format as the Config parameter of the Chatbot CreateDoc operation. If this parameter is not specified, the default parsing and chunking policy of Chatbot is used.
	//
	// example:
	//
	// {}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The effective end time of the document. The time must be in UTC and in the same format as StartDate. If this parameter is not specified, the effective end time is not set or modified.
	//
	// example:
	//
	// 2027-12-14T00:00:00Z
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The name of the Resource Access Management (RAM) role that EventBridge is authorized to assume under your account to access the Chatbot knowledge base. You must create the role in the RAM console and set the trusted service to Event Bus.
	//
	// This parameter is required.
	//
	// example:
	//
	// AliyunEventBridgeDefaultRole
	RoleName *string `json:"RoleName,omitempty" xml:"RoleName,omitempty"`
	// The effective start time of the document. The time must be in UTC and in the yyyy-MM-dd\"T\"HH:mm:ss\"Z\" format. If this parameter is not specified, the effective start time is not set or modified.
	//
	// example:
	//
	// 2026-12-14T00:00:00Z
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The list of tag IDs. This parameter follows the same format as the TagIds parameter (List<Long>) of the Chatbot CreateDoc or SyncDoc operation. If a specified tag does not exist, the Gtag.NotFound.Tag error is returned.
	//
	// example:
	//
	// [123,456]
	TagIds []*int64 `json:"TagIds,omitempty" xml:"TagIds,omitempty" type:"Repeated"`
}

func (s SinkLingqueKnowledgeBaseParameters) String() string {
	return dara.Prettify(s)
}

func (s SinkLingqueKnowledgeBaseParameters) GoString() string {
	return s.String()
}

func (s *SinkLingqueKnowledgeBaseParameters) GetAgentKey() *string {
	return s.AgentKey
}

func (s *SinkLingqueKnowledgeBaseParameters) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *SinkLingqueKnowledgeBaseParameters) GetConfig() *string {
	return s.Config
}

func (s *SinkLingqueKnowledgeBaseParameters) GetEndDate() *string {
	return s.EndDate
}

func (s *SinkLingqueKnowledgeBaseParameters) GetRoleName() *string {
	return s.RoleName
}

func (s *SinkLingqueKnowledgeBaseParameters) GetStartDate() *string {
	return s.StartDate
}

func (s *SinkLingqueKnowledgeBaseParameters) GetTagIds() []*int64 {
	return s.TagIds
}

func (s *SinkLingqueKnowledgeBaseParameters) SetAgentKey(v string) *SinkLingqueKnowledgeBaseParameters {
	s.AgentKey = &v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) SetCategoryId(v int64) *SinkLingqueKnowledgeBaseParameters {
	s.CategoryId = &v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) SetConfig(v string) *SinkLingqueKnowledgeBaseParameters {
	s.Config = &v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) SetEndDate(v string) *SinkLingqueKnowledgeBaseParameters {
	s.EndDate = &v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) SetRoleName(v string) *SinkLingqueKnowledgeBaseParameters {
	s.RoleName = &v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) SetStartDate(v string) *SinkLingqueKnowledgeBaseParameters {
	s.StartDate = &v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) SetTagIds(v []*int64) *SinkLingqueKnowledgeBaseParameters {
	s.TagIds = v
	return s
}

func (s *SinkLingqueKnowledgeBaseParameters) Validate() error {
	return dara.Validate(s)
}
