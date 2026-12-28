// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListFileCategoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFileCategoryList(v []*SddpListFileCategoriesResponseBodyFileCategoryList) *SddpListFileCategoriesResponseBody
	GetFileCategoryList() []*SddpListFileCategoriesResponseBodyFileCategoryList
	SetRequestId(v string) *SddpListFileCategoriesResponseBody
	GetRequestId() *string
}

type SddpListFileCategoriesResponseBody struct {
	// The list of file categories.
	FileCategoryList []*SddpListFileCategoriesResponseBodyFileCategoryList `json:"FileCategoryList,omitempty" xml:"FileCategoryList,omitempty" type:"Repeated"`
	// The unique identifier of the request. You can use it to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpListFileCategoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpListFileCategoriesResponseBody) GoString() string {
	return s.String()
}

func (s *SddpListFileCategoriesResponseBody) GetFileCategoryList() []*SddpListFileCategoriesResponseBodyFileCategoryList {
	return s.FileCategoryList
}

func (s *SddpListFileCategoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpListFileCategoriesResponseBody) SetFileCategoryList(v []*SddpListFileCategoriesResponseBodyFileCategoryList) *SddpListFileCategoriesResponseBody {
	s.FileCategoryList = v
	return s
}

func (s *SddpListFileCategoriesResponseBody) SetRequestId(v string) *SddpListFileCategoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpListFileCategoriesResponseBody) Validate() error {
	if s.FileCategoryList != nil {
		for _, item := range s.FileCategoryList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpListFileCategoriesResponseBodyFileCategoryList struct {
	// The file category code. You can obtain it by calling SddpListFileCategories.
	//
	// example:
	//
	// 3
	Code *int64 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The name of the file category.
	//
	// example:
	//
	// Document
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s SddpListFileCategoriesResponseBodyFileCategoryList) String() string {
	return dara.Prettify(s)
}

func (s SddpListFileCategoriesResponseBodyFileCategoryList) GoString() string {
	return s.String()
}

func (s *SddpListFileCategoriesResponseBodyFileCategoryList) GetCode() *int64 {
	return s.Code
}

func (s *SddpListFileCategoriesResponseBodyFileCategoryList) GetName() *string {
	return s.Name
}

func (s *SddpListFileCategoriesResponseBodyFileCategoryList) SetCode(v int64) *SddpListFileCategoriesResponseBodyFileCategoryList {
	s.Code = &v
	return s
}

func (s *SddpListFileCategoriesResponseBodyFileCategoryList) SetName(v string) *SddpListFileCategoriesResponseBodyFileCategoryList {
	s.Name = &v
	return s
}

func (s *SddpListFileCategoriesResponseBodyFileCategoryList) Validate() error {
	return dara.Validate(s)
}
