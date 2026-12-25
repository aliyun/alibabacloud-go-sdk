// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchTenantTableKnowledgeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbId(v string) *SearchTenantTableKnowledgeRequest
	GetDbId() *string
	SetLimit(v int32) *SearchTenantTableKnowledgeRequest
	GetLimit() *int32
	SetModel(v string) *SearchTenantTableKnowledgeRequest
	GetModel() *string
	SetQuery(v string) *SearchTenantTableKnowledgeRequest
	GetQuery() *string
	SetSessionId(v string) *SearchTenantTableKnowledgeRequest
	GetSessionId() *string
}

type SearchTenantTableKnowledgeRequest struct {
	// The database ID. This parameter is optional. If you specify this parameter, the system searches for tables within the specified database. If you do not specify this parameter, the system searches for tables across databases at the tenant level.
	//
	// example:
	//
	// 78459741
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The maximum number of table knowledge entries to return. Default value: 20. Maximum value: 50.
	//
	// example:
	//
	// 20
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The name of the selected model. Only Qwen series models are supported.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The description for searching tables by using natural language.
	//
	// This parameter is required.
	//
	// example:
	//
	// Help me find tables related to user orders
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The session ID. This parameter is optional.
	//
	// example:
	//
	// 48363552-225c-4c93-aeab-ea9b9d064b96
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s SearchTenantTableKnowledgeRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchTenantTableKnowledgeRequest) GoString() string {
	return s.String()
}

func (s *SearchTenantTableKnowledgeRequest) GetDbId() *string {
	return s.DbId
}

func (s *SearchTenantTableKnowledgeRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *SearchTenantTableKnowledgeRequest) GetModel() *string {
	return s.Model
}

func (s *SearchTenantTableKnowledgeRequest) GetQuery() *string {
	return s.Query
}

func (s *SearchTenantTableKnowledgeRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *SearchTenantTableKnowledgeRequest) SetDbId(v string) *SearchTenantTableKnowledgeRequest {
	s.DbId = &v
	return s
}

func (s *SearchTenantTableKnowledgeRequest) SetLimit(v int32) *SearchTenantTableKnowledgeRequest {
	s.Limit = &v
	return s
}

func (s *SearchTenantTableKnowledgeRequest) SetModel(v string) *SearchTenantTableKnowledgeRequest {
	s.Model = &v
	return s
}

func (s *SearchTenantTableKnowledgeRequest) SetQuery(v string) *SearchTenantTableKnowledgeRequest {
	s.Query = &v
	return s
}

func (s *SearchTenantTableKnowledgeRequest) SetSessionId(v string) *SearchTenantTableKnowledgeRequest {
	s.SessionId = &v
	return s
}

func (s *SearchTenantTableKnowledgeRequest) Validate() error {
	return dara.Validate(s)
}
