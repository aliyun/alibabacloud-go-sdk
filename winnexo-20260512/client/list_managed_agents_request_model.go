// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListManagedAgentsRequest
	GetAppToken() *string
	SetGraphName(v string) *ListManagedAgentsRequest
	GetGraphName() *string
	SetIsActive(v bool) *ListManagedAgentsRequest
	GetIsActive() *bool
	SetKeyword(v string) *ListManagedAgentsRequest
	GetKeyword() *string
	SetOpsUserCode(v string) *ListManagedAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListManagedAgentsRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListManagedAgentsRequest
	GetPage() *int64
	SetPageSize(v int64) *ListManagedAgentsRequest
	GetPageSize() *int64
	SetTenantId(v string) *ListManagedAgentsRequest
	GetTenantId() *string
}

type ListManagedAgentsRequest struct {
	// The platform application token issued by the console. If you specify this parameter, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The technical name of the graph. This parameter is empty when no graph is bound.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The activation status filter. Valid values: true: Enabled records. false: Disabled records. If you do not specify this parameter, records in both states are queried.
	//
	// example:
	//
	// true
	IsActive *bool `json:"isActive,omitempty" xml:"isActive,omitempty"`
	// The keyword used to match the technical name or display name of the digital employee. The match is case-insensitive.
	//
	// example:
	//
	// Sales
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The current page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of entries per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tenant ID. This is a common parameter. If you do not specify this parameter, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListManagedAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListManagedAgentsRequest) GoString() string {
	return s.String()
}

func (s *ListManagedAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListManagedAgentsRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *ListManagedAgentsRequest) GetIsActive() *bool {
	return s.IsActive
}

func (s *ListManagedAgentsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListManagedAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListManagedAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListManagedAgentsRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListManagedAgentsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListManagedAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListManagedAgentsRequest) SetAppToken(v string) *ListManagedAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *ListManagedAgentsRequest) SetGraphName(v string) *ListManagedAgentsRequest {
	s.GraphName = &v
	return s
}

func (s *ListManagedAgentsRequest) SetIsActive(v bool) *ListManagedAgentsRequest {
	s.IsActive = &v
	return s
}

func (s *ListManagedAgentsRequest) SetKeyword(v string) *ListManagedAgentsRequest {
	s.Keyword = &v
	return s
}

func (s *ListManagedAgentsRequest) SetOpsUserCode(v string) *ListManagedAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListManagedAgentsRequest) SetOpsUserId(v string) *ListManagedAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListManagedAgentsRequest) SetPage(v int64) *ListManagedAgentsRequest {
	s.Page = &v
	return s
}

func (s *ListManagedAgentsRequest) SetPageSize(v int64) *ListManagedAgentsRequest {
	s.PageSize = &v
	return s
}

func (s *ListManagedAgentsRequest) SetTenantId(v string) *ListManagedAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *ListManagedAgentsRequest) Validate() error {
	return dara.Validate(s)
}
