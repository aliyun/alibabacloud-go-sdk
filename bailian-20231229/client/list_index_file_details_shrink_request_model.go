// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIndexFileDetailsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDocumentName(v string) *ListIndexFileDetailsShrinkRequest
	GetDocumentName() *string
	SetDocumentStatus(v string) *ListIndexFileDetailsShrinkRequest
	GetDocumentStatus() *string
	SetEnableNameLike(v string) *ListIndexFileDetailsShrinkRequest
	GetEnableNameLike() *string
	SetFileIdsShrink(v string) *ListIndexFileDetailsShrinkRequest
	GetFileIdsShrink() *string
	SetIndexId(v string) *ListIndexFileDetailsShrinkRequest
	GetIndexId() *string
	SetPageNumber(v int32) *ListIndexFileDetailsShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListIndexFileDetailsShrinkRequest
	GetPageSize() *int32
}

type ListIndexFileDetailsShrinkRequest struct {
	// Filters the returned file detail list by file name. Default value: empty. This indicates that the results are not filtered by file name.
	//
	// example:
	//
	// Translation platform O&M document
	DocumentName *string `json:"DocumentName,omitempty" xml:"DocumentName,omitempty"`
	// Filters the returned file list by file import status. Valid values:
	//
	// - INSERT_ERROR: Index import failed.
	//
	// - RUNNING: Index building in progress.
	//
	// - DELETED: Deleted.
	//
	// - FINISH: Index built successfully.
	//
	// - PARSE_FAILED: Parsing failed.
	//
	// - DOC_PARSING: Parsing in progress.
	//
	// Default value: empty. This indicates that the results are not filtered by file import status.
	//
	// example:
	//
	// FINISH
	DocumentStatus *string `json:"DocumentStatus,omitempty" xml:"DocumentStatus,omitempty"`
	// Specifies whether to enable fuzzy match for file names. This parameter is used together with the `DocumentName` parameter. Valid values:
	//
	// - true: Enables fuzzy match for the returned file list based on file names.
	//
	// - false: Disables fuzzy match and uses exact match based on file names.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	EnableNameLike *string `json:"EnableNameLike,omitempty" xml:"EnableNameLike,omitempty"`
	// The list of file IDs to query. You can specify up to 100 file IDs in a single query.
	FileIdsShrink *string `json:"FileIds,omitempty" xml:"FileIds,omitempty"`
	// The knowledge base ID, which is the `Data.Id` value returned by the **CreateIndex*	- operation.
	//
	// example:
	//
	// 79c0alxxxx
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// The page number to query. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Specifies the number of files to return per page for a paged query. Maximum value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListIndexFileDetailsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIndexFileDetailsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListIndexFileDetailsShrinkRequest) GetDocumentName() *string {
	return s.DocumentName
}

func (s *ListIndexFileDetailsShrinkRequest) GetDocumentStatus() *string {
	return s.DocumentStatus
}

func (s *ListIndexFileDetailsShrinkRequest) GetEnableNameLike() *string {
	return s.EnableNameLike
}

func (s *ListIndexFileDetailsShrinkRequest) GetFileIdsShrink() *string {
	return s.FileIdsShrink
}

func (s *ListIndexFileDetailsShrinkRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *ListIndexFileDetailsShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListIndexFileDetailsShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListIndexFileDetailsShrinkRequest) SetDocumentName(v string) *ListIndexFileDetailsShrinkRequest {
	s.DocumentName = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) SetDocumentStatus(v string) *ListIndexFileDetailsShrinkRequest {
	s.DocumentStatus = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) SetEnableNameLike(v string) *ListIndexFileDetailsShrinkRequest {
	s.EnableNameLike = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) SetFileIdsShrink(v string) *ListIndexFileDetailsShrinkRequest {
	s.FileIdsShrink = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) SetIndexId(v string) *ListIndexFileDetailsShrinkRequest {
	s.IndexId = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) SetPageNumber(v int32) *ListIndexFileDetailsShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) SetPageSize(v int32) *ListIndexFileDetailsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListIndexFileDetailsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
