// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUsersInfoByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMarker(v string) *ListUsersInfoByProjectRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListUsersInfoByProjectRequest
	GetMaxItem() *int32
}

type ListUsersInfoByProjectRequest struct {
	// The pagination cursor reserved for compatibility with existing calls. The current implementation does not split results based on this value.
	//
	// example:
	//
	// example_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The page size parameter reserved for compatibility with existing calls. Default value: 10. The value must be greater than 0 when specified. The current implementation does not truncate the list based on this value.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
}

func (s ListUsersInfoByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUsersInfoByProjectRequest) GoString() string {
	return s.String()
}

func (s *ListUsersInfoByProjectRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListUsersInfoByProjectRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListUsersInfoByProjectRequest) SetMarker(v string) *ListUsersInfoByProjectRequest {
	s.Marker = &v
	return s
}

func (s *ListUsersInfoByProjectRequest) SetMaxItem(v int32) *ListUsersInfoByProjectRequest {
	s.MaxItem = &v
	return s
}

func (s *ListUsersInfoByProjectRequest) Validate() error {
	return dara.Validate(s)
}
