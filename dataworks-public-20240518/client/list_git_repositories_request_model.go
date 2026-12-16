// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitRepositoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListGitRepositoriesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListGitRepositoriesRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListGitRepositoriesRequest
	GetProjectId() *int64
}

type ListGitRepositoriesRequest struct {
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 100.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListGitRepositoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGitRepositoriesRequest) GoString() string {
	return s.String()
}

func (s *ListGitRepositoriesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitRepositoriesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitRepositoriesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitRepositoriesRequest) SetPageNumber(v int32) *ListGitRepositoriesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListGitRepositoriesRequest) SetPageSize(v int32) *ListGitRepositoriesRequest {
	s.PageSize = &v
	return s
}

func (s *ListGitRepositoriesRequest) SetProjectId(v int64) *ListGitRepositoriesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListGitRepositoriesRequest) Validate() error {
	return dara.Validate(s)
}
