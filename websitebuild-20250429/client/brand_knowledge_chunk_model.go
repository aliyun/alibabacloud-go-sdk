// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeChunk interface {
	dara.Model
	String() string
	GoString() string
	SetChunkId(v string) *BrandKnowledgeChunk
	GetChunkId() *string
	SetContent(v string) *BrandKnowledgeChunk
	GetContent() *string
	SetHierarchicalTitle(v string) *BrandKnowledgeChunk
	GetHierarchicalTitle() *string
	SetPageNumber(v int32) *BrandKnowledgeChunk
	GetPageNumber() *int32
}

type BrandKnowledgeChunk struct {
	// example:
	//
	// chunk_example001
	ChunkId *string `json:"ChunkId,omitempty" xml:"ChunkId,omitempty"`
	// example:
	//
	// 示例科技提供企业软件服务。
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// example:
	//
	// 产品与服务
	HierarchicalTitle *string `json:"HierarchicalTitle,omitempty" xml:"HierarchicalTitle,omitempty"`
	// example:
	//
	// 2
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
}

func (s BrandKnowledgeChunk) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeChunk) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeChunk) GetChunkId() *string {
	return s.ChunkId
}

func (s *BrandKnowledgeChunk) GetContent() *string {
	return s.Content
}

func (s *BrandKnowledgeChunk) GetHierarchicalTitle() *string {
	return s.HierarchicalTitle
}

func (s *BrandKnowledgeChunk) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *BrandKnowledgeChunk) SetChunkId(v string) *BrandKnowledgeChunk {
	s.ChunkId = &v
	return s
}

func (s *BrandKnowledgeChunk) SetContent(v string) *BrandKnowledgeChunk {
	s.Content = &v
	return s
}

func (s *BrandKnowledgeChunk) SetHierarchicalTitle(v string) *BrandKnowledgeChunk {
	s.HierarchicalTitle = &v
	return s
}

func (s *BrandKnowledgeChunk) SetPageNumber(v int32) *BrandKnowledgeChunk {
	s.PageNumber = &v
	return s
}

func (s *BrandKnowledgeChunk) Validate() error {
	return dara.Validate(s)
}
