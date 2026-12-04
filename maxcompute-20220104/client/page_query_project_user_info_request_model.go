// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPageQueryProjectUserInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *PageQueryProjectUserInfoRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *PageQueryProjectUserInfoRequest
	GetPageSize() *int32
	SetUserId(v string) *PageQueryProjectUserInfoRequest
	GetUserId() *string
	SetUserName(v string) *PageQueryProjectUserInfoRequest
	GetUserName() *string
}

type PageQueryProjectUserInfoRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The user ID used for filtering. Substring matching is used.
	//
	// example:
	//
	// 1234567890123456
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
	// The username used for filtering. Substring matching is used.
	//
	// example:
	//
	// example_user
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s PageQueryProjectUserInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s PageQueryProjectUserInfoRequest) GoString() string {
	return s.String()
}

func (s *PageQueryProjectUserInfoRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *PageQueryProjectUserInfoRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *PageQueryProjectUserInfoRequest) GetUserId() *string {
	return s.UserId
}

func (s *PageQueryProjectUserInfoRequest) GetUserName() *string {
	return s.UserName
}

func (s *PageQueryProjectUserInfoRequest) SetPageNumber(v int32) *PageQueryProjectUserInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *PageQueryProjectUserInfoRequest) SetPageSize(v int32) *PageQueryProjectUserInfoRequest {
	s.PageSize = &v
	return s
}

func (s *PageQueryProjectUserInfoRequest) SetUserId(v string) *PageQueryProjectUserInfoRequest {
	s.UserId = &v
	return s
}

func (s *PageQueryProjectUserInfoRequest) SetUserName(v string) *PageQueryProjectUserInfoRequest {
	s.UserName = &v
	return s
}

func (s *PageQueryProjectUserInfoRequest) Validate() error {
	return dara.Validate(s)
}
