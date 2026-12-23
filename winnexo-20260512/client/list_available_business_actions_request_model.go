// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableBusinessActionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAvailableBusinessActionsRequest
	GetAppToken() *string
	SetEmployeeRefs(v []*string) *ListAvailableBusinessActionsRequest
	GetEmployeeRefs() []*string
	SetOpsUserCode(v string) *ListAvailableBusinessActionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAvailableBusinessActionsRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListAvailableBusinessActionsRequest
	GetPage() *int64
	SetPageSize(v int64) *ListAvailableBusinessActionsRequest
	GetPageSize() *int64
	SetSearch(v string) *ListAvailableBusinessActionsRequest
	GetSearch() *string
	SetTenantId(v string) *ListAvailableBusinessActionsRequest
	GetTenantId() *string
}

type ListAvailableBusinessActionsRequest struct {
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
	EmployeeRefs []*string `json:"employeeRefs,omitempty" xml:"employeeRefs,omitempty" type:"Repeated"`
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

func (s ListAvailableBusinessActionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableBusinessActionsRequest) GoString() string {
	return s.String()
}

func (s *ListAvailableBusinessActionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAvailableBusinessActionsRequest) GetEmployeeRefs() []*string {
	return s.EmployeeRefs
}

func (s *ListAvailableBusinessActionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAvailableBusinessActionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAvailableBusinessActionsRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListAvailableBusinessActionsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAvailableBusinessActionsRequest) GetSearch() *string {
	return s.Search
}

func (s *ListAvailableBusinessActionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAvailableBusinessActionsRequest) SetAppToken(v string) *ListAvailableBusinessActionsRequest {
	s.AppToken = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetEmployeeRefs(v []*string) *ListAvailableBusinessActionsRequest {
	s.EmployeeRefs = v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetOpsUserCode(v string) *ListAvailableBusinessActionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetOpsUserId(v string) *ListAvailableBusinessActionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetPage(v int64) *ListAvailableBusinessActionsRequest {
	s.Page = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetPageSize(v int64) *ListAvailableBusinessActionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetSearch(v string) *ListAvailableBusinessActionsRequest {
	s.Search = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) SetTenantId(v string) *ListAvailableBusinessActionsRequest {
	s.TenantId = &v
	return s
}

func (s *ListAvailableBusinessActionsRequest) Validate() error {
	return dara.Validate(s)
}
