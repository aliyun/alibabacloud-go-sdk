// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListReferenceFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetObjectId(v string) *ListReferenceFilesRequest
	GetObjectId() *string
	SetPageNumber(v int32) *ListReferenceFilesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListReferenceFilesRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListReferenceFilesRequest
	GetProjectId() *int64
}

type ListReferenceFilesRequest struct {
	// The ID of the node or workflow.
	//
	// This parameter is required.
	//
	// example:
	//
	// node-id
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 23620
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListReferenceFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListReferenceFilesRequest) GoString() string {
	return s.String()
}

func (s *ListReferenceFilesRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListReferenceFilesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListReferenceFilesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListReferenceFilesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListReferenceFilesRequest) SetObjectId(v string) *ListReferenceFilesRequest {
	s.ObjectId = &v
	return s
}

func (s *ListReferenceFilesRequest) SetPageNumber(v int32) *ListReferenceFilesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListReferenceFilesRequest) SetPageSize(v int32) *ListReferenceFilesRequest {
	s.PageSize = &v
	return s
}

func (s *ListReferenceFilesRequest) SetProjectId(v int64) *ListReferenceFilesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListReferenceFilesRequest) Validate() error {
	return dara.Validate(s)
}
