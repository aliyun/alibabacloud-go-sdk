// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetrieveKnowledgePointsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFocusObjectsShrink(v string) *RetrieveKnowledgePointsShrinkRequest
	GetFocusObjectsShrink() *string
	SetKnowledgeBaseIdsShrink(v string) *RetrieveKnowledgePointsShrinkRequest
	GetKnowledgeBaseIdsShrink() *string
	SetKnowledgePointTypesShrink(v string) *RetrieveKnowledgePointsShrinkRequest
	GetKnowledgePointTypesShrink() *string
	SetMaxResults(v int32) *RetrieveKnowledgePointsShrinkRequest
	GetMaxResults() *int32
	SetQuery(v string) *RetrieveKnowledgePointsShrinkRequest
	GetQuery() *string
}

type RetrieveKnowledgePointsShrinkRequest struct {
	// The graph objects to focus the search on. You can specify up to 2 unique objects. The objects must be within the current authorized search scope and do not expand permissions.
	FocusObjectsShrink *string `json:"FocusObjects,omitempty" xml:"FocusObjects,omitempty"`
	// The list of knowledge base IDs to restrict the search. You can specify 1 to 50 unique IDs. If this parameter is omitted, knowledge bases are discovered within the authorization scope of the current caller. If knowledge bases are explicitly specified, access permissions are checked for each one. If the caller lacks permissions for any specified knowledge base, the entire request fails.
	KnowledgeBaseIdsShrink *string `json:"KnowledgeBaseIds,omitempty" xml:"KnowledgeBaseIds,omitempty"`
	// The knowledge point types to restrict the search. You can specify 1 to 3 unique types: GRAPH (knowledge graph), WIKI (wiki page), and KNOWLEDGE_CONTENT (knowledge content). If this parameter is omitted, no type filtering is applied. If FocusObjects is specified, the type list must include GRAPH. If no relevant hits are found for a specified type, no results of that type are returned.
	KnowledgePointTypesShrink *string `json:"KnowledgePointTypes,omitempty" xml:"KnowledgePointTypes,omitempty"`
	// The maximum number of hits across all knowledge bases combined. Default value: 10. Valid values: 1 to 50. This is not a quota per knowledge base, nor is it a page size.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The natural language question. The value cannot be empty after leading and trailing whitespace is removed and can contain up to 256 Unicode code points.
	//
	// This parameter is required.
	//
	// example:
	//
	// How is sales revenue calculated, and which tables does it come from?
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s RetrieveKnowledgePointsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RetrieveKnowledgePointsShrinkRequest) GoString() string {
	return s.String()
}

func (s *RetrieveKnowledgePointsShrinkRequest) GetFocusObjectsShrink() *string {
	return s.FocusObjectsShrink
}

func (s *RetrieveKnowledgePointsShrinkRequest) GetKnowledgeBaseIdsShrink() *string {
	return s.KnowledgeBaseIdsShrink
}

func (s *RetrieveKnowledgePointsShrinkRequest) GetKnowledgePointTypesShrink() *string {
	return s.KnowledgePointTypesShrink
}

func (s *RetrieveKnowledgePointsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *RetrieveKnowledgePointsShrinkRequest) GetQuery() *string {
	return s.Query
}

func (s *RetrieveKnowledgePointsShrinkRequest) SetFocusObjectsShrink(v string) *RetrieveKnowledgePointsShrinkRequest {
	s.FocusObjectsShrink = &v
	return s
}

func (s *RetrieveKnowledgePointsShrinkRequest) SetKnowledgeBaseIdsShrink(v string) *RetrieveKnowledgePointsShrinkRequest {
	s.KnowledgeBaseIdsShrink = &v
	return s
}

func (s *RetrieveKnowledgePointsShrinkRequest) SetKnowledgePointTypesShrink(v string) *RetrieveKnowledgePointsShrinkRequest {
	s.KnowledgePointTypesShrink = &v
	return s
}

func (s *RetrieveKnowledgePointsShrinkRequest) SetMaxResults(v int32) *RetrieveKnowledgePointsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *RetrieveKnowledgePointsShrinkRequest) SetQuery(v string) *RetrieveKnowledgePointsShrinkRequest {
	s.Query = &v
	return s
}

func (s *RetrieveKnowledgePointsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
