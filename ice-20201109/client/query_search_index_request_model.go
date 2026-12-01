// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySearchIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIndexType(v string) *QuerySearchIndexRequest
	GetIndexType() *string
	SetSearchLibName(v string) *QuerySearchIndexRequest
	GetSearchLibName() *string
}

type QuerySearchIndexRequest struct {
	// The index type. Valid values:
	//
	// - mm: Large model.
	//
	// - face: Face.
	//
	// - aiLabel: Smart tag.
	//
	// This parameter is required.
	//
	// example:
	//
	// mm
	IndexType *string `json:"IndexType,omitempty" xml:"IndexType,omitempty"`
	// The name of the search library.
	//
	// - If you do not specify a search library name, the search index is created in the default search library of IMS by default. Default value: ims-default-search-lib.
	//
	// - You can also call the [QuerySearchLib](https://help.aliyun.com/document_detail/2584455.html) operation to query existing search libraries.
	//
	// example:
	//
	// test1
	SearchLibName *string `json:"SearchLibName,omitempty" xml:"SearchLibName,omitempty"`
}

func (s QuerySearchIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s QuerySearchIndexRequest) GoString() string {
	return s.String()
}

func (s *QuerySearchIndexRequest) GetIndexType() *string {
	return s.IndexType
}

func (s *QuerySearchIndexRequest) GetSearchLibName() *string {
	return s.SearchLibName
}

func (s *QuerySearchIndexRequest) SetIndexType(v string) *QuerySearchIndexRequest {
	s.IndexType = &v
	return s
}

func (s *QuerySearchIndexRequest) SetSearchLibName(v string) *QuerySearchIndexRequest {
	s.SearchLibName = &v
	return s
}

func (s *QuerySearchIndexRequest) Validate() error {
	return dara.Validate(s)
}
