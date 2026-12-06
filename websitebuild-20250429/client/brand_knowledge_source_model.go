// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeSource interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *BrandKnowledgeSource
	GetContent() *string
	SetContentHash(v string) *BrandKnowledgeSource
	GetContentHash() *string
	SetDocumentId(v string) *BrandKnowledgeSource
	GetDocumentId() *string
	SetSourceUrl(v string) *BrandKnowledgeSource
	GetSourceUrl() *string
}

type BrandKnowledgeSource struct {
	// The extracted or parsed content.
	//
	// example:
	//
	// Example Technology provides enterprise software services
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The content hash of the material body.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ContentHash *string `json:"ContentHash,omitempty" xml:"ContentHash,omitempty"`
	// The knowledge base document ID.
	//
	// example:
	//
	// bkd_example001
	DocumentId *string `json:"DocumentId,omitempty" xml:"DocumentId,omitempty"`
	// The source web address of the material.
	//
	// example:
	//
	// https://example.com/about
	SourceUrl *string `json:"SourceUrl,omitempty" xml:"SourceUrl,omitempty"`
}

func (s BrandKnowledgeSource) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeSource) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeSource) GetContent() *string {
	return s.Content
}

func (s *BrandKnowledgeSource) GetContentHash() *string {
	return s.ContentHash
}

func (s *BrandKnowledgeSource) GetDocumentId() *string {
	return s.DocumentId
}

func (s *BrandKnowledgeSource) GetSourceUrl() *string {
	return s.SourceUrl
}

func (s *BrandKnowledgeSource) SetContent(v string) *BrandKnowledgeSource {
	s.Content = &v
	return s
}

func (s *BrandKnowledgeSource) SetContentHash(v string) *BrandKnowledgeSource {
	s.ContentHash = &v
	return s
}

func (s *BrandKnowledgeSource) SetDocumentId(v string) *BrandKnowledgeSource {
	s.DocumentId = &v
	return s
}

func (s *BrandKnowledgeSource) SetSourceUrl(v string) *BrandKnowledgeSource {
	s.SourceUrl = &v
	return s
}

func (s *BrandKnowledgeSource) Validate() error {
	return dara.Validate(s)
}
