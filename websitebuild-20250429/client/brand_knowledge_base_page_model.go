// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeBasePage interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPageNum(v int32) *BrandKnowledgeBasePage
	GetCurrentPageNum() *int32
	SetData(v []*BrandKnowledgeBase) *BrandKnowledgeBasePage
	GetData() []*BrandKnowledgeBase
	SetPageSize(v int32) *BrandKnowledgeBasePage
	GetPageSize() *int32
	SetTotalItemNum(v int32) *BrandKnowledgeBasePage
	GetTotalItemNum() *int32
	SetTotalPageNum(v int32) *BrandKnowledgeBasePage
	GetTotalPageNum() *int32
}

type BrandKnowledgeBasePage struct {
	// The current page number, starting from 1.
	//
	// example:
	//
	// 1
	CurrentPageNum *int32 `json:"CurrentPageNum,omitempty" xml:"CurrentPageNum,omitempty"`
	// The list of records on the current page.
	Data []*BrandKnowledgeBase `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The maximum number of records returned per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total count of matching records.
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

func (s BrandKnowledgeBasePage) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeBasePage) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeBasePage) GetCurrentPageNum() *int32 {
	return s.CurrentPageNum
}

func (s *BrandKnowledgeBasePage) GetData() []*BrandKnowledgeBase {
	return s.Data
}

func (s *BrandKnowledgeBasePage) GetPageSize() *int32 {
	return s.PageSize
}

func (s *BrandKnowledgeBasePage) GetTotalItemNum() *int32 {
	return s.TotalItemNum
}

func (s *BrandKnowledgeBasePage) GetTotalPageNum() *int32 {
	return s.TotalPageNum
}

func (s *BrandKnowledgeBasePage) SetCurrentPageNum(v int32) *BrandKnowledgeBasePage {
	s.CurrentPageNum = &v
	return s
}

func (s *BrandKnowledgeBasePage) SetData(v []*BrandKnowledgeBase) *BrandKnowledgeBasePage {
	s.Data = v
	return s
}

func (s *BrandKnowledgeBasePage) SetPageSize(v int32) *BrandKnowledgeBasePage {
	s.PageSize = &v
	return s
}

func (s *BrandKnowledgeBasePage) SetTotalItemNum(v int32) *BrandKnowledgeBasePage {
	s.TotalItemNum = &v
	return s
}

func (s *BrandKnowledgeBasePage) SetTotalPageNum(v int32) *BrandKnowledgeBasePage {
	s.TotalPageNum = &v
	return s
}

func (s *BrandKnowledgeBasePage) Validate() error {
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
