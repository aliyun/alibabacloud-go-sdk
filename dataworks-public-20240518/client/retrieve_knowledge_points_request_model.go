// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetrieveKnowledgePointsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFocusObjects(v []*RetrieveKnowledgePointsRequestFocusObjects) *RetrieveKnowledgePointsRequest
	GetFocusObjects() []*RetrieveKnowledgePointsRequestFocusObjects
	SetKnowledgeBaseIds(v []*string) *RetrieveKnowledgePointsRequest
	GetKnowledgeBaseIds() []*string
	SetKnowledgePointTypes(v []*string) *RetrieveKnowledgePointsRequest
	GetKnowledgePointTypes() []*string
	SetMaxResults(v int32) *RetrieveKnowledgePointsRequest
	GetMaxResults() *int32
	SetQuery(v string) *RetrieveKnowledgePointsRequest
	GetQuery() *string
}

type RetrieveKnowledgePointsRequest struct {
	// The graph objects to focus the search on. You can specify up to 2 unique objects. The objects must be within the current authorized search scope and do not expand permissions.
	FocusObjects []*RetrieveKnowledgePointsRequestFocusObjects `json:"FocusObjects,omitempty" xml:"FocusObjects,omitempty" type:"Repeated"`
	// The list of knowledge base IDs to restrict the search. You can specify 1 to 50 unique IDs. If this parameter is omitted, knowledge bases are discovered within the authorization scope of the current caller. If knowledge bases are explicitly specified, access permissions are checked for each one. If the caller lacks permissions for any specified knowledge base, the entire request fails.
	KnowledgeBaseIds []*string `json:"KnowledgeBaseIds,omitempty" xml:"KnowledgeBaseIds,omitempty" type:"Repeated"`
	// The knowledge point types to restrict the search. You can specify 1 to 3 unique types: GRAPH (knowledge graph), WIKI (wiki page), and KNOWLEDGE_CONTENT (knowledge content). If this parameter is omitted, no type filtering is applied. If FocusObjects is specified, the type list must include GRAPH. If no relevant hits are found for a specified type, no results of that type are returned.
	KnowledgePointTypes []*string `json:"KnowledgePointTypes,omitempty" xml:"KnowledgePointTypes,omitempty" type:"Repeated"`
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

func (s RetrieveKnowledgePointsRequest) String() string {
	return dara.Prettify(s)
}

func (s RetrieveKnowledgePointsRequest) GoString() string {
	return s.String()
}

func (s *RetrieveKnowledgePointsRequest) GetFocusObjects() []*RetrieveKnowledgePointsRequestFocusObjects {
	return s.FocusObjects
}

func (s *RetrieveKnowledgePointsRequest) GetKnowledgeBaseIds() []*string {
	return s.KnowledgeBaseIds
}

func (s *RetrieveKnowledgePointsRequest) GetKnowledgePointTypes() []*string {
	return s.KnowledgePointTypes
}

func (s *RetrieveKnowledgePointsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *RetrieveKnowledgePointsRequest) GetQuery() *string {
	return s.Query
}

func (s *RetrieveKnowledgePointsRequest) SetFocusObjects(v []*RetrieveKnowledgePointsRequestFocusObjects) *RetrieveKnowledgePointsRequest {
	s.FocusObjects = v
	return s
}

func (s *RetrieveKnowledgePointsRequest) SetKnowledgeBaseIds(v []*string) *RetrieveKnowledgePointsRequest {
	s.KnowledgeBaseIds = v
	return s
}

func (s *RetrieveKnowledgePointsRequest) SetKnowledgePointTypes(v []*string) *RetrieveKnowledgePointsRequest {
	s.KnowledgePointTypes = v
	return s
}

func (s *RetrieveKnowledgePointsRequest) SetMaxResults(v int32) *RetrieveKnowledgePointsRequest {
	s.MaxResults = &v
	return s
}

func (s *RetrieveKnowledgePointsRequest) SetQuery(v string) *RetrieveKnowledgePointsRequest {
	s.Query = &v
	return s
}

func (s *RetrieveKnowledgePointsRequest) Validate() error {
	if s.FocusObjects != nil {
		for _, item := range s.FocusObjects {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type RetrieveKnowledgePointsRequestFocusObjects struct {
	// The ID used to locate the knowledge point. Copy this value exactly as it appears in the search results and use it together with the corresponding KnowledgeBaseId and Type. Do not parse or convert this value.
	//
	// This parameter is required.
	//
	// example:
	//
	// node-sales
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the knowledge base to which the knowledge point belongs. This parameter is used together with Type and Id to locate the knowledge point.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345678-1234-4234-8234-123456789abc
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The category used to retrieve the knowledge point. Use GRAPH for the current focus objects and graph nodes.
	//
	// This parameter is required.
	//
	// example:
	//
	// GRAPH
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s RetrieveKnowledgePointsRequestFocusObjects) String() string {
	return dara.Prettify(s)
}

func (s RetrieveKnowledgePointsRequestFocusObjects) GoString() string {
	return s.String()
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) GetId() *string {
	return s.Id
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) GetType() *string {
	return s.Type
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) SetId(v string) *RetrieveKnowledgePointsRequestFocusObjects {
	s.Id = &v
	return s
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) SetKnowledgeBaseId(v string) *RetrieveKnowledgePointsRequestFocusObjects {
	s.KnowledgeBaseId = &v
	return s
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) SetType(v string) *RetrieveKnowledgePointsRequestFocusObjects {
	s.Type = &v
	return s
}

func (s *RetrieveKnowledgePointsRequestFocusObjects) Validate() error {
	return dara.Validate(s)
}
