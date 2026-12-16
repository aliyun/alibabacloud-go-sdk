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
	// The list of knowledge base IDs to search. Specify 1 to 50 unique IDs. If omitted, the service discovers knowledge bases that the caller is authorized to access. If specified, the service checks access to each knowledge base. The entire request fails if the caller lacks access to any of them.
	KnowledgeBaseIdsShrink *string `json:"KnowledgeBaseIds,omitempty" xml:"KnowledgeBaseIds,omitempty"`
	// The types of knowledge points to include in the search. Specify 1 to 3 distinct types: `GRAPH` (knowledge graph), `WIKI` (wiki page), or `KNOWLEDGE_CONTENT` (knowledge content). If omitted, no type filter is applied. If you specify `FocusObjects`, the list must include `GRAPH`. The service returns results for a selected type only if it finds relevant matches of that type.
	KnowledgePointTypesShrink *string `json:"KnowledgePointTypes,omitempty" xml:"KnowledgePointTypes,omitempty"`
	// The maximum number of hits across all knowledge bases combined. Default value: 10. Valid values: 1 to 50. This is not a quota per knowledge base, nor is it a page size.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The natural language question. After trimming leading and trailing whitespace, the question must be non-empty and contain no more than 256 Unicode code points.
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
