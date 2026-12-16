// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileDetectCustomEventNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListFileDetectCustomEventNameRequest
	GetCurrentPage() *int32
	SetIdList(v []*int64) *ListFileDetectCustomEventNameRequest
	GetIdList() []*int64
	SetMaxResults(v int32) *ListFileDetectCustomEventNameRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFileDetectCustomEventNameRequest
	GetNextToken() *string
	SetPageSize(v int32) *ListFileDetectCustomEventNameRequest
	GetPageSize() *int32
}

type ListFileDetectCustomEventNameRequest struct {
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The list of threat tag IDs.
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
	// The maximum number of entries to return per request.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The NextToken value returned for pagination.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0pfERHZN5pu6k+AtdhNE3kgQEK36GujZ5on+tWdc+4WoaoMP/kUNxxxx
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of entries per page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListFileDetectCustomEventNameRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomEventNameRequest) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomEventNameRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFileDetectCustomEventNameRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *ListFileDetectCustomEventNameRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFileDetectCustomEventNameRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFileDetectCustomEventNameRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFileDetectCustomEventNameRequest) SetCurrentPage(v int32) *ListFileDetectCustomEventNameRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListFileDetectCustomEventNameRequest) SetIdList(v []*int64) *ListFileDetectCustomEventNameRequest {
	s.IdList = v
	return s
}

func (s *ListFileDetectCustomEventNameRequest) SetMaxResults(v int32) *ListFileDetectCustomEventNameRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFileDetectCustomEventNameRequest) SetNextToken(v string) *ListFileDetectCustomEventNameRequest {
	s.NextToken = &v
	return s
}

func (s *ListFileDetectCustomEventNameRequest) SetPageSize(v int32) *ListFileDetectCustomEventNameRequest {
	s.PageSize = &v
	return s
}

func (s *ListFileDetectCustomEventNameRequest) Validate() error {
	return dara.Validate(s)
}
