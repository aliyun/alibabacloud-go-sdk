// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeChunkPage interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPageNum(v int32) *BrandKnowledgeChunkPage
	GetCurrentPageNum() *int32
	SetData(v []*BrandKnowledgeChunk) *BrandKnowledgeChunkPage
	GetData() []*BrandKnowledgeChunk
	SetPageSize(v int32) *BrandKnowledgeChunkPage
	GetPageSize() *int32
	SetTotalItemNum(v int32) *BrandKnowledgeChunkPage
	GetTotalItemNum() *int32
	SetTotalPageNum(v int32) *BrandKnowledgeChunkPage
	GetTotalPageNum() *int32
}

type BrandKnowledgeChunkPage struct {
	// The current page number, starting from 1.
	//
	// example:
	//
	// 1
	CurrentPageNum *int32 `json:"CurrentPageNum,omitempty" xml:"CurrentPageNum,omitempty"`
	// The list of records on the current page.
	Data []*BrandKnowledgeChunk `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The maximum number of records returned per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of matching records.
	//
	// example:
	//
	// 28
	TotalItemNum *int32 `json:"TotalItemNum,omitempty" xml:"TotalItemNum,omitempty"`
	// The total number of pages for matching records.
	//
	// example:
	//
	// 2
	TotalPageNum *int32 `json:"TotalPageNum,omitempty" xml:"TotalPageNum,omitempty"`
}

func (s BrandKnowledgeChunkPage) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeChunkPage) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeChunkPage) GetCurrentPageNum() *int32 {
	return s.CurrentPageNum
}

func (s *BrandKnowledgeChunkPage) GetData() []*BrandKnowledgeChunk {
	return s.Data
}

func (s *BrandKnowledgeChunkPage) GetPageSize() *int32 {
	return s.PageSize
}

func (s *BrandKnowledgeChunkPage) GetTotalItemNum() *int32 {
	return s.TotalItemNum
}

func (s *BrandKnowledgeChunkPage) GetTotalPageNum() *int32 {
	return s.TotalPageNum
}

func (s *BrandKnowledgeChunkPage) SetCurrentPageNum(v int32) *BrandKnowledgeChunkPage {
	s.CurrentPageNum = &v
	return s
}

func (s *BrandKnowledgeChunkPage) SetData(v []*BrandKnowledgeChunk) *BrandKnowledgeChunkPage {
	s.Data = v
	return s
}

func (s *BrandKnowledgeChunkPage) SetPageSize(v int32) *BrandKnowledgeChunkPage {
	s.PageSize = &v
	return s
}

func (s *BrandKnowledgeChunkPage) SetTotalItemNum(v int32) *BrandKnowledgeChunkPage {
	s.TotalItemNum = &v
	return s
}

func (s *BrandKnowledgeChunkPage) SetTotalPageNum(v int32) *BrandKnowledgeChunkPage {
	s.TotalPageNum = &v
	return s
}

func (s *BrandKnowledgeChunkPage) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
