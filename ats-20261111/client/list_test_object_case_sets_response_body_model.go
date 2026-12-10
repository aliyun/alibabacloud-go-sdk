// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCaseSetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTestObjectCaseSetsResponseBodyData) *ListTestObjectCaseSetsResponseBody
	GetData() *ListTestObjectCaseSetsResponseBodyData
	SetRequestId(v string) *ListTestObjectCaseSetsResponseBody
	GetRequestId() *string
}

type ListTestObjectCaseSetsResponseBody struct {
	// This parameter is required.
	Data *ListTestObjectCaseSetsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListTestObjectCaseSetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsResponseBody) GetData() *ListTestObjectCaseSetsResponseBodyData {
	return s.Data
}

func (s *ListTestObjectCaseSetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTestObjectCaseSetsResponseBody) SetData(v *ListTestObjectCaseSetsResponseBodyData) *ListTestObjectCaseSetsResponseBody {
	s.Data = v
	return s
}

func (s *ListTestObjectCaseSetsResponseBody) SetRequestId(v string) *ListTestObjectCaseSetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectCaseSetsResponseBodyData struct {
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// This parameter is required.
	Items []*ListTestObjectCaseSetsResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 本页最多返回的条数，默认 20。
	//
	// This parameter is required.
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListTestObjectCaseSetsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListTestObjectCaseSetsResponseBodyData) GetItems() []*ListTestObjectCaseSetsResponseBodyDataItems {
	return s.Items
}

func (s *ListTestObjectCaseSetsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectCaseSetsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectCaseSetsResponseBodyData) SetHasMore(v bool) *ListTestObjectCaseSetsResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyData) SetItems(v []*ListTestObjectCaseSetsResponseBodyDataItems) *ListTestObjectCaseSetsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyData) SetMaxResults(v int32) *ListTestObjectCaseSetsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyData) SetNextToken(v string) *ListTestObjectCaseSetsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTestObjectCaseSetsResponseBodyDataItems struct {
	// This parameter is required.
	CaseCount *int64 `json:"CaseCount,omitempty" xml:"CaseCount,omitempty"`
	// 对象管理用例集的数值 ID。
	//
	// This parameter is required.
	CaseSetId *int64 `json:"CaseSetId,omitempty" xml:"CaseSetId,omitempty"`
	// This parameter is required.
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// This parameter is required.
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListTestObjectCaseSetsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) GetCaseCount() *int64 {
	return s.CaseCount
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) GetCaseSetId() *int64 {
	return s.CaseSetId
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) GetType() *string {
	return s.Type
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) SetCaseCount(v int64) *ListTestObjectCaseSetsResponseBodyDataItems {
	s.CaseCount = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) SetCaseSetId(v int64) *ListTestObjectCaseSetsResponseBodyDataItems {
	s.CaseSetId = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) SetName(v string) *ListTestObjectCaseSetsResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) SetType(v string) *ListTestObjectCaseSetsResponseBodyDataItems {
	s.Type = &v
	return s
}

func (s *ListTestObjectCaseSetsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
