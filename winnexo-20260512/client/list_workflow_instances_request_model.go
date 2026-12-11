// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkflowInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListWorkflowInstancesRequest
	GetAppToken() *string
	SetBusinessId(v string) *ListWorkflowInstancesRequest
	GetBusinessId() *string
	SetCollaborationGroupId(v string) *ListWorkflowInstancesRequest
	GetCollaborationGroupId() *string
	SetInitiator(v string) *ListWorkflowInstancesRequest
	GetInitiator() *string
	SetKeyword(v string) *ListWorkflowInstancesRequest
	GetKeyword() *string
	SetOpsUserCode(v string) *ListWorkflowInstancesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListWorkflowInstancesRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListWorkflowInstancesRequest
	GetPage() *int64
	SetPageSize(v int64) *ListWorkflowInstancesRequest
	GetPageSize() *int64
	SetSortBy(v string) *ListWorkflowInstancesRequest
	GetSortBy() *string
	SetSortOrder(v string) *ListWorkflowInstancesRequest
	GetSortOrder() *string
	SetStatus(v string) *ListWorkflowInstancesRequest
	GetStatus() *string
	SetTenantId(v string) *ListWorkflowInstancesRequest
	GetTenantId() *string
}

type ListWorkflowInstancesRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The exact requirement ID.
	//
	// example:
	//
	// REQ-1001
	BusinessId *string `json:"businessId,omitempty" xml:"businessId,omitempty"`
	// The collaboration space ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_20261016_abc123
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The exact external initiator label.
	//
	// example:
	//
	// External initiator Zhang San
	Initiator *string `json:"initiator,omitempty" xml:"initiator,omitempty"`
	// The keyword used to search titles or requirement IDs.
	//
	// example:
	//
	// Quarterly Report
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of entries per page. Valid values: 1 to 100.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The field used for sorting.
	//
	// example:
	//
	// createdAt
	SortBy *string `json:"sortBy,omitempty" xml:"sortBy,omitempty"`
	// The sort direction.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"sortOrder,omitempty" xml:"sortOrder,omitempty"`
	// The status used to filter instances. Valid values: Running, Completed, Failed, and Terminated.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, pass this parameter explicitly by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListWorkflowInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkflowInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListWorkflowInstancesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListWorkflowInstancesRequest) GetBusinessId() *string {
	return s.BusinessId
}

func (s *ListWorkflowInstancesRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *ListWorkflowInstancesRequest) GetInitiator() *string {
	return s.Initiator
}

func (s *ListWorkflowInstancesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListWorkflowInstancesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListWorkflowInstancesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListWorkflowInstancesRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListWorkflowInstancesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListWorkflowInstancesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListWorkflowInstancesRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *ListWorkflowInstancesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListWorkflowInstancesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListWorkflowInstancesRequest) SetAppToken(v string) *ListWorkflowInstancesRequest {
	s.AppToken = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetBusinessId(v string) *ListWorkflowInstancesRequest {
	s.BusinessId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetCollaborationGroupId(v string) *ListWorkflowInstancesRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetInitiator(v string) *ListWorkflowInstancesRequest {
	s.Initiator = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetKeyword(v string) *ListWorkflowInstancesRequest {
	s.Keyword = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetOpsUserCode(v string) *ListWorkflowInstancesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetOpsUserId(v string) *ListWorkflowInstancesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetPage(v int64) *ListWorkflowInstancesRequest {
	s.Page = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetPageSize(v int64) *ListWorkflowInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetSortBy(v string) *ListWorkflowInstancesRequest {
	s.SortBy = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetSortOrder(v string) *ListWorkflowInstancesRequest {
	s.SortOrder = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetStatus(v string) *ListWorkflowInstancesRequest {
	s.Status = &v
	return s
}

func (s *ListWorkflowInstancesRequest) SetTenantId(v string) *ListWorkflowInstancesRequest {
	s.TenantId = &v
	return s
}

func (s *ListWorkflowInstancesRequest) Validate() error {
	return dara.Validate(s)
}
