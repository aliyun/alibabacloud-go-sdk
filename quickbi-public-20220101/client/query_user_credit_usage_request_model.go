// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserCreditUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNum(v int32) *QueryUserCreditUsageRequest
	GetPageNum() *int32
	SetPageSize(v int32) *QueryUserCreditUsageRequest
	GetPageSize() *int32
	SetUserGroupIds(v string) *QueryUserCreditUsageRequest
	GetUserGroupIds() *string
	SetUserIds(v string) *QueryUserCreditUsageRequest
	GetUserIds() *string
}

type QueryUserCreditUsageRequest struct {
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries to return on each page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of user group IDs to query, separated by commas. Members of child user groups are recursively included.
	//
	// example:
	//
	// dasdaf
	UserGroupIds *string `json:"UserGroupIds,omitempty" xml:"UserGroupIds,omitempty"`
	// The list of user IDs to query, separated by commas. If both UserIds and UserGroupIds are specified, the union of the two is used. If neither is specified, all active members in the organization are queried.
	//
	// example:
	//
	// sdasda
	UserIds *string `json:"UserIds,omitempty" xml:"UserIds,omitempty"`
}

func (s QueryUserCreditUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryUserCreditUsageRequest) GoString() string {
	return s.String()
}

func (s *QueryUserCreditUsageRequest) GetPageNum() *int32 {
	return s.PageNum
}

func (s *QueryUserCreditUsageRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryUserCreditUsageRequest) GetUserGroupIds() *string {
	return s.UserGroupIds
}

func (s *QueryUserCreditUsageRequest) GetUserIds() *string {
	return s.UserIds
}

func (s *QueryUserCreditUsageRequest) SetPageNum(v int32) *QueryUserCreditUsageRequest {
	s.PageNum = &v
	return s
}

func (s *QueryUserCreditUsageRequest) SetPageSize(v int32) *QueryUserCreditUsageRequest {
	s.PageSize = &v
	return s
}

func (s *QueryUserCreditUsageRequest) SetUserGroupIds(v string) *QueryUserCreditUsageRequest {
	s.UserGroupIds = &v
	return s
}

func (s *QueryUserCreditUsageRequest) SetUserIds(v string) *QueryUserCreditUsageRequest {
	s.UserIds = &v
	return s
}

func (s *QueryUserCreditUsageRequest) Validate() error {
	return dara.Validate(s)
}
