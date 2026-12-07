// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchKnowledgeBaseShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *SearchKnowledgeBaseShrinkRequest
	GetBodyShrink() *string
}

type SearchKnowledgeBaseShrinkRequest struct {
	// The search text and the search configuration overrides for the current request. If the mode, count, fusion, and reranking parameters are omitted, the knowledge base configuration is used. If the knowledge base is not configured, the system default values specified in each field description are used. If metadataFilter is omitted, no metadata filtering is applied.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SearchKnowledgeBaseShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseShrinkRequest) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *SearchKnowledgeBaseShrinkRequest) SetBodyShrink(v string) *SearchKnowledgeBaseShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *SearchKnowledgeBaseShrinkRequest) Validate() error {
	return dara.Validate(s)
}
