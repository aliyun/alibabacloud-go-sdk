// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableBusinessActionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAvailableBusinessActionsShrinkRequest
	GetAppToken() *string
	SetEmployeeRefsShrink(v string) *ListAvailableBusinessActionsShrinkRequest
	GetEmployeeRefsShrink() *string
	SetOpsUserCode(v string) *ListAvailableBusinessActionsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAvailableBusinessActionsShrinkRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListAvailableBusinessActionsShrinkRequest
	GetPage() *int64
	SetPageSize(v int64) *ListAvailableBusinessActionsShrinkRequest
	GetPageSize() *int64
	SetSearch(v string) *ListAvailableBusinessActionsShrinkRequest
	GetSearch() *string
	SetTenantId(v string) *ListAvailableBusinessActionsShrinkRequest
	GetTenantId() *string
}

type ListAvailableBusinessActionsShrinkRequest struct {
	// The access token of the application to call.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The list of digital employee references used to match business actions. Joint matching with multiple digital employees is supported.
	//
	// example:
	//
	// ["sales_assistant"]
	EmployeeRefsShrink *string `json:"employeeRefs,omitempty" xml:"employeeRefs,omitempty"`
	// The user identifier code of the user on whose behalf the request is made.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The user ID of the user on whose behalf the request is made.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number for the query. Valid values: 1 to 2147483647. Default value: 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of business actions to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The search keyword for business actions.
	//
	// example:
	//
	// Follow up
	Search *string `json:"search,omitempty" xml:"search,omitempty"`
	// The ID of the tenant to which the request belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAvailableBusinessActionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetEmployeeRefsShrink() *string {
	return s.EmployeeRefsShrink
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetSearch() *string {
	return s.Search
}

func (s *ListAvailableBusinessActionsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetAppToken(v string) *ListAvailableBusinessActionsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetEmployeeRefsShrink(v string) *ListAvailableBusinessActionsShrinkRequest {
	s.EmployeeRefsShrink = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetOpsUserCode(v string) *ListAvailableBusinessActionsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetOpsUserId(v string) *ListAvailableBusinessActionsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetPage(v int64) *ListAvailableBusinessActionsShrinkRequest {
	s.Page = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetPageSize(v int64) *ListAvailableBusinessActionsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetSearch(v string) *ListAvailableBusinessActionsShrinkRequest {
	s.Search = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) SetTenantId(v string) *ListAvailableBusinessActionsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *ListAvailableBusinessActionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
