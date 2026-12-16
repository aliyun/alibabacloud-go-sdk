// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileDetectCustomEventNameResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListFileDetectCustomEventNameResponseBodyData) *ListFileDetectCustomEventNameResponseBody
	GetData() []*ListFileDetectCustomEventNameResponseBodyData
	SetPageInfo(v *ListFileDetectCustomEventNameResponseBodyPageInfo) *ListFileDetectCustomEventNameResponseBody
	GetPageInfo() *ListFileDetectCustomEventNameResponseBodyPageInfo
	SetRequestId(v string) *ListFileDetectCustomEventNameResponseBody
	GetRequestId() *string
}

type ListFileDetectCustomEventNameResponseBody struct {
	// The returned data.
	Data []*ListFileDetectCustomEventNameResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *ListFileDetectCustomEventNameResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 3956048F-9D73-5EDB-834B-4827BB483977
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListFileDetectCustomEventNameResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomEventNameResponseBody) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomEventNameResponseBody) GetData() []*ListFileDetectCustomEventNameResponseBodyData {
	return s.Data
}

func (s *ListFileDetectCustomEventNameResponseBody) GetPageInfo() *ListFileDetectCustomEventNameResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListFileDetectCustomEventNameResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFileDetectCustomEventNameResponseBody) SetData(v []*ListFileDetectCustomEventNameResponseBodyData) *ListFileDetectCustomEventNameResponseBody {
	s.Data = v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBody) SetPageInfo(v *ListFileDetectCustomEventNameResponseBodyPageInfo) *ListFileDetectCustomEventNameResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBody) SetRequestId(v string) *ListFileDetectCustomEventNameResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFileDetectCustomEventNameResponseBodyData struct {
	// The name of the threat tag.
	//
	// example:
	//
	// WebShell
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// The ID of the threat tag.
	//
	// example:
	//
	// 273698***
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s ListFileDetectCustomEventNameResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomEventNameResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomEventNameResponseBodyData) GetEventName() *string {
	return s.EventName
}

func (s *ListFileDetectCustomEventNameResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *ListFileDetectCustomEventNameResponseBodyData) SetEventName(v string) *ListFileDetectCustomEventNameResponseBodyData {
	s.EventName = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyData) SetId(v int64) *ListFileDetectCustomEventNameResponseBodyData {
	s.Id = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyData) Validate() error {
	return dara.Validate(s)
}

type ListFileDetectCustomEventNameResponseBodyPageInfo struct {
	// The number of entries on the current page.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The page number of the current page in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return per request.
	//
	// example:
	//
	// 1000
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The NextToken value returned for pagination.
	//
	// example:
	//
	// B604532DEF982B875E8360A6EFA3B***
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The maximum number of entries per page in a paged query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries returned.
	//
	// example:
	//
	// 27
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListFileDetectCustomEventNameResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomEventNameResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) SetCount(v int32) *ListFileDetectCustomEventNameResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) SetCurrentPage(v int32) *ListFileDetectCustomEventNameResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) SetMaxResults(v int32) *ListFileDetectCustomEventNameResponseBodyPageInfo {
	s.MaxResults = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) SetNextToken(v string) *ListFileDetectCustomEventNameResponseBodyPageInfo {
	s.NextToken = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) SetPageSize(v int32) *ListFileDetectCustomEventNameResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) SetTotalCount(v int32) *ListFileDetectCustomEventNameResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
