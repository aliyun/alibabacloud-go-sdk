// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchTableKnowledgeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbId(v string) *SearchTableKnowledgeRequest
	GetDbId() *string
	SetModel(v string) *SearchTableKnowledgeRequest
	GetModel() *string
	SetQuery(v string) *SearchTableKnowledgeRequest
	GetQuery() *string
}

type SearchTableKnowledgeRequest struct {
	// The database ID. You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) operation to obtain the database ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1***
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The name of the selected model. Only Qwen series models are supported.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The user query information.
	//
	// example:
	//
	// Check the current canary release status
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s SearchTableKnowledgeRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchTableKnowledgeRequest) GoString() string {
	return s.String()
}

func (s *SearchTableKnowledgeRequest) GetDbId() *string {
	return s.DbId
}

func (s *SearchTableKnowledgeRequest) GetModel() *string {
	return s.Model
}

func (s *SearchTableKnowledgeRequest) GetQuery() *string {
	return s.Query
}

func (s *SearchTableKnowledgeRequest) SetDbId(v string) *SearchTableKnowledgeRequest {
	s.DbId = &v
	return s
}

func (s *SearchTableKnowledgeRequest) SetModel(v string) *SearchTableKnowledgeRequest {
	s.Model = &v
	return s
}

func (s *SearchTableKnowledgeRequest) SetQuery(v string) *SearchTableKnowledgeRequest {
	s.Query = &v
	return s
}

func (s *SearchTableKnowledgeRequest) Validate() error {
	return dara.Validate(s)
}
