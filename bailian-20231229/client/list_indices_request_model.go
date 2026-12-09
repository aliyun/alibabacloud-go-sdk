// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIndicesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIndexId(v string) *ListIndicesRequest
	GetIndexId() *string
	SetIndexName(v string) *ListIndicesRequest
	GetIndexName() *string
	SetPageNumber(v string) *ListIndicesRequest
	GetPageNumber() *string
	SetPageSize(v string) *ListIndicesRequest
	GetPageSize() *string
}

type ListIndicesRequest struct {
	// The ID of the knowledge base, which is the `Data.Id` value returned by the CreateIndex operation.
	//
	// example:
	//
	// otoru9xxxx
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// The name of the knowledge base. You can search for a knowledge base by name. The name must be 1 to 20 characters in length and can contain Unicode letters, including English letters, Chinese characters, and digits. It can also contain colons (:), underscores (_), periods (.), and hyphens (-).
	//
	// Default value: empty. An empty value indicates that all knowledge bases in the specified workspace are queried.
	//
	// example:
	//
	// idx_status_score
	IndexName *string `json:"IndexName,omitempty" xml:"IndexName,omitempty"`
	// The page number to query. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *string `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of knowledge bases to return on each page in a paged query. There is no maximum limit for paging.
	//
	// Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListIndicesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIndicesRequest) GoString() string {
	return s.String()
}

func (s *ListIndicesRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *ListIndicesRequest) GetIndexName() *string {
	return s.IndexName
}

func (s *ListIndicesRequest) GetPageNumber() *string {
	return s.PageNumber
}

func (s *ListIndicesRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *ListIndicesRequest) SetIndexId(v string) *ListIndicesRequest {
	s.IndexId = &v
	return s
}

func (s *ListIndicesRequest) SetIndexName(v string) *ListIndicesRequest {
	s.IndexName = &v
	return s
}

func (s *ListIndicesRequest) SetPageNumber(v string) *ListIndicesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListIndicesRequest) SetPageSize(v string) *ListIndicesRequest {
	s.PageSize = &v
	return s
}

func (s *ListIndicesRequest) Validate() error {
	return dara.Validate(s)
}
