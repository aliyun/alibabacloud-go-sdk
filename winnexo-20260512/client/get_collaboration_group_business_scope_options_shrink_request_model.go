// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupBusinessScopeOptionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetCollaborationGroupId() *string
	SetCoreObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetCoreObjectType() *string
	SetDirectRelationsShrink(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetDirectRelationsShrink() *string
	SetGraphName(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetGraphName() *string
	SetIncludeAttributeOptions(v bool) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetIncludeAttributeOptions() *bool
	SetOpsUserCode(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest
	GetTenantId() *string
}

type GetCollaborationGroupBusinessScopeOptionsShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration space, such as cg_123456.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The technical name of the core object type for the business scope. If omitted, only core object type candidates are returned.
	//
	// example:
	//
	// opportunity
	CoreObjectType *string `json:"coreObjectType,omitempty" xml:"coreObjectType,omitempty"`
	// The selected direct relations. After submission, the two-hop candidates that can be further expanded and the corresponding attribute whitelist are returned.
	//
	// example:
	//
	// [{"targetObjectType":"account","relationPath":["belongs_to"]}]
	DirectRelationsShrink *string `json:"directRelations,omitempty" xml:"directRelations,omitempty"`
	// The technical name of the published semantic graph. If omitted, only configurable graphs are returned.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// Specifies whether to return the attribute candidates for the core object, selected relations, and analysis views at the same time. Default value: true.
	//
	// example:
	//
	// true
	IncludeAttributeOptions *bool `json:"includeAttributeOptions,omitempty" xml:"includeAttributeOptions,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetCoreObjectType() *string {
	return s.CoreObjectType
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetDirectRelationsShrink() *string {
	return s.DirectRelationsShrink
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetIncludeAttributeOptions() *bool {
	return s.IncludeAttributeOptions
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetAppToken(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetCollaborationGroupId(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetCoreObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.CoreObjectType = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetDirectRelationsShrink(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.DirectRelationsShrink = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetGraphName(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetIncludeAttributeOptions(v bool) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.IncludeAttributeOptions = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetOpsUserCode(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetOpsUserId(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) SetTenantId(v string) *GetCollaborationGroupBusinessScopeOptionsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
