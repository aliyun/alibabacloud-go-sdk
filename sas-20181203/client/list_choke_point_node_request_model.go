// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChokePointNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListChokePointNodeRequest
	GetCurrentPage() *int32
	SetNodeName(v string) *ListChokePointNodeRequest
	GetNodeName() *string
	SetPageSize(v int32) *ListChokePointNodeRequest
	GetPageSize() *int32
}

type ListChokePointNodeRequest struct {
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The name of the choke point. Fuzzy matching is supported.
	//
	// example:
	//
	// admin-role
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The number of entries to return on each page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListChokePointNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s ListChokePointNodeRequest) GoString() string {
	return s.String()
}

func (s *ListChokePointNodeRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListChokePointNodeRequest) GetNodeName() *string {
	return s.NodeName
}

func (s *ListChokePointNodeRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListChokePointNodeRequest) SetCurrentPage(v int32) *ListChokePointNodeRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListChokePointNodeRequest) SetNodeName(v string) *ListChokePointNodeRequest {
	s.NodeName = &v
	return s
}

func (s *ListChokePointNodeRequest) SetPageSize(v int32) *ListChokePointNodeRequest {
	s.PageSize = &v
	return s
}

func (s *ListChokePointNodeRequest) Validate() error {
	return dara.Validate(s)
}
