// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSqlFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFuzzySqlFileName(v string) *ListSqlFilesRequest
	GetFuzzySqlFileName() *string
	SetParentId(v string) *ListSqlFilesRequest
	GetParentId() *string
}

type ListSqlFilesRequest struct {
	// The name of the query script for fuzzy matching.
	//
	// example:
	//
	// order-analysis
	FuzzySqlFileName *string `json:"fuzzySqlFileName,omitempty" xml:"fuzzySqlFileName,omitempty"`
	// The ID of the parent folder.
	//
	// example:
	//
	// f47ac10b-58cc-xxxx-xxxx-xxxxxxxxxxxx
	ParentId *string `json:"parentId,omitempty" xml:"parentId,omitempty"`
}

func (s ListSqlFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSqlFilesRequest) GoString() string {
	return s.String()
}

func (s *ListSqlFilesRequest) GetFuzzySqlFileName() *string {
	return s.FuzzySqlFileName
}

func (s *ListSqlFilesRequest) GetParentId() *string {
	return s.ParentId
}

func (s *ListSqlFilesRequest) SetFuzzySqlFileName(v string) *ListSqlFilesRequest {
	s.FuzzySqlFileName = &v
	return s
}

func (s *ListSqlFilesRequest) SetParentId(v string) *ListSqlFilesRequest {
	s.ParentId = &v
	return s
}

func (s *ListSqlFilesRequest) Validate() error {
	return dara.Validate(s)
}
