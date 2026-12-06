// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeMaterialPage interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPageNum(v int32) *BrandKnowledgeMaterialPage
	GetCurrentPageNum() *int32
	SetData(v []*BrandKnowledgeMaterial) *BrandKnowledgeMaterialPage
	GetData() []*BrandKnowledgeMaterial
	SetPageSize(v int32) *BrandKnowledgeMaterialPage
	GetPageSize() *int32
	SetTotalItemNum(v int32) *BrandKnowledgeMaterialPage
	GetTotalItemNum() *int32
	SetTotalPageNum(v int32) *BrandKnowledgeMaterialPage
	GetTotalPageNum() *int32
}

type BrandKnowledgeMaterialPage struct {
	// The current page number, starting from 1.
	//
	// example:
	//
	// 1
	CurrentPageNum *int32 `json:"CurrentPageNum,omitempty" xml:"CurrentPageNum,omitempty"`
	// The list of records on the current page.
	Data []*BrandKnowledgeMaterial `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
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
	// The total page count for matching records.
	//
	// example:
	//
	// 2
	TotalPageNum *int32 `json:"TotalPageNum,omitempty" xml:"TotalPageNum,omitempty"`
}

func (s BrandKnowledgeMaterialPage) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeMaterialPage) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeMaterialPage) GetCurrentPageNum() *int32 {
	return s.CurrentPageNum
}

func (s *BrandKnowledgeMaterialPage) GetData() []*BrandKnowledgeMaterial {
	return s.Data
}

func (s *BrandKnowledgeMaterialPage) GetPageSize() *int32 {
	return s.PageSize
}

func (s *BrandKnowledgeMaterialPage) GetTotalItemNum() *int32 {
	return s.TotalItemNum
}

func (s *BrandKnowledgeMaterialPage) GetTotalPageNum() *int32 {
	return s.TotalPageNum
}

func (s *BrandKnowledgeMaterialPage) SetCurrentPageNum(v int32) *BrandKnowledgeMaterialPage {
	s.CurrentPageNum = &v
	return s
}

func (s *BrandKnowledgeMaterialPage) SetData(v []*BrandKnowledgeMaterial) *BrandKnowledgeMaterialPage {
	s.Data = v
	return s
}

func (s *BrandKnowledgeMaterialPage) SetPageSize(v int32) *BrandKnowledgeMaterialPage {
	s.PageSize = &v
	return s
}

func (s *BrandKnowledgeMaterialPage) SetTotalItemNum(v int32) *BrandKnowledgeMaterialPage {
	s.TotalItemNum = &v
	return s
}

func (s *BrandKnowledgeMaterialPage) SetTotalPageNum(v int32) *BrandKnowledgeMaterialPage {
	s.TotalPageNum = &v
	return s
}

func (s *BrandKnowledgeMaterialPage) Validate() error {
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
