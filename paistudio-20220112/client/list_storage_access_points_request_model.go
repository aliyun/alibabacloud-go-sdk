// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStorageAccessPointsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessPointName(v string) *ListStorageAccessPointsRequest
	GetAccessPointName() *string
	SetFileSystemId(v string) *ListStorageAccessPointsRequest
	GetFileSystemId() *string
	SetPageNumber(v int32) *ListStorageAccessPointsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListStorageAccessPointsRequest
	GetPageSize() *int32
	SetRoleArn(v string) *ListStorageAccessPointsRequest
	GetRoleArn() *string
}

type ListStorageAccessPointsRequest struct {
	// The search keyword.
	//
	// example:
	//
	// data
	AccessPointName *string `json:"AccessPointName,omitempty" xml:"AccessPointName,omitempty"`
	// The file system ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// bmcpfs-290tacda0jlotrqhssi
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of items per page.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ARN of the role.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1042612830144667:role/cpfs-ap-root-role
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
}

func (s ListStorageAccessPointsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListStorageAccessPointsRequest) GoString() string {
	return s.String()
}

func (s *ListStorageAccessPointsRequest) GetAccessPointName() *string {
	return s.AccessPointName
}

func (s *ListStorageAccessPointsRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *ListStorageAccessPointsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListStorageAccessPointsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListStorageAccessPointsRequest) GetRoleArn() *string {
	return s.RoleArn
}

func (s *ListStorageAccessPointsRequest) SetAccessPointName(v string) *ListStorageAccessPointsRequest {
	s.AccessPointName = &v
	return s
}

func (s *ListStorageAccessPointsRequest) SetFileSystemId(v string) *ListStorageAccessPointsRequest {
	s.FileSystemId = &v
	return s
}

func (s *ListStorageAccessPointsRequest) SetPageNumber(v int32) *ListStorageAccessPointsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListStorageAccessPointsRequest) SetPageSize(v int32) *ListStorageAccessPointsRequest {
	s.PageSize = &v
	return s
}

func (s *ListStorageAccessPointsRequest) SetRoleArn(v string) *ListStorageAccessPointsRequest {
	s.RoleArn = &v
	return s
}

func (s *ListStorageAccessPointsRequest) Validate() error {
	return dara.Validate(s)
}
