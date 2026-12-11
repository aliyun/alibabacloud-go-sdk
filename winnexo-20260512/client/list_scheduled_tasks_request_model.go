// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListScheduledTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListScheduledTasksRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *ListScheduledTasksRequest
	GetCollaborationGroupId() *string
	SetCreatorOnly(v bool) *ListScheduledTasksRequest
	GetCreatorOnly() *bool
	SetKeyword(v string) *ListScheduledTasksRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListScheduledTasksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListScheduledTasksRequest
	GetNextToken() *string
	SetOpsUserCode(v string) *ListScheduledTasksRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListScheduledTasksRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListScheduledTasksRequest
	GetPage() *int64
	SetPageSize(v int64) *ListScheduledTasksRequest
	GetPageSize() *int64
	SetTenantId(v string) *ListScheduledTasksRequest
	GetTenantId() *string
	SetVisibilities(v []*string) *ListScheduledTasksRequest
	GetVisibilities() []*string
}

type ListScheduledTasksRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration group to which the task belongs, such as cg_101. If specified, a group space task is created, and the caller must be a valid group member. If left empty, a personal task is created.
	//
	// example:
	//
	// exampleCollaborationGroupId
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// Specifies whether to view only tasks created by yourself. This parameter takes effect only at the group level. At the personal level, tasks are always your own. If not passed, no filtering is applied.
	//
	// example:
	//
	// true
	CreatorOnly *bool `json:"creatorOnly,omitempty" xml:"creatorOnly,omitempty"`
	// The keyword in the rule name for fuzzy match.
	//
	// example:
	//
	// Sample keyword
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of records to return for this request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to retrieve the next page.
	//
	// example:
	//
	// eHiB8vca1XDyBT0cNAmThA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The page number for pagination. Default value: 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of entries to return per page.
	//
	// > The maximum number of entries returned per page is 30.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// Filters tasks by visibility scope. Valid values: PRIVATE (visible only to the creator and group owner), COLLABORATIVE (visible to specified collaboration members), and PUBLIC (visible to all group members). If this parameter is not passed or an empty list is passed, no filtering is applied. This parameter takes effect only at the group level (when collaborationGroupId is passed) and is ignored at the personal level.
	//
	// example:
	//
	// ["PRIVATE"]
	Visibilities []*string `json:"visibilities,omitempty" xml:"visibilities,omitempty" type:"Repeated"`
}

func (s ListScheduledTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListScheduledTasksRequest) GoString() string {
	return s.String()
}

func (s *ListScheduledTasksRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListScheduledTasksRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *ListScheduledTasksRequest) GetCreatorOnly() *bool {
	return s.CreatorOnly
}

func (s *ListScheduledTasksRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListScheduledTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListScheduledTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListScheduledTasksRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListScheduledTasksRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListScheduledTasksRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListScheduledTasksRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListScheduledTasksRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListScheduledTasksRequest) GetVisibilities() []*string {
	return s.Visibilities
}

func (s *ListScheduledTasksRequest) SetAppToken(v string) *ListScheduledTasksRequest {
	s.AppToken = &v
	return s
}

func (s *ListScheduledTasksRequest) SetCollaborationGroupId(v string) *ListScheduledTasksRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *ListScheduledTasksRequest) SetCreatorOnly(v bool) *ListScheduledTasksRequest {
	s.CreatorOnly = &v
	return s
}

func (s *ListScheduledTasksRequest) SetKeyword(v string) *ListScheduledTasksRequest {
	s.Keyword = &v
	return s
}

func (s *ListScheduledTasksRequest) SetMaxResults(v int32) *ListScheduledTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListScheduledTasksRequest) SetNextToken(v string) *ListScheduledTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListScheduledTasksRequest) SetOpsUserCode(v string) *ListScheduledTasksRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListScheduledTasksRequest) SetOpsUserId(v string) *ListScheduledTasksRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListScheduledTasksRequest) SetPage(v int64) *ListScheduledTasksRequest {
	s.Page = &v
	return s
}

func (s *ListScheduledTasksRequest) SetPageSize(v int64) *ListScheduledTasksRequest {
	s.PageSize = &v
	return s
}

func (s *ListScheduledTasksRequest) SetTenantId(v string) *ListScheduledTasksRequest {
	s.TenantId = &v
	return s
}

func (s *ListScheduledTasksRequest) SetVisibilities(v []*string) *ListScheduledTasksRequest {
	s.Visibilities = v
	return s
}

func (s *ListScheduledTasksRequest) Validate() error {
	return dara.Validate(s)
}
