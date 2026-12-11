// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCollaborationGroupBusinessScopeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetCollaborationGroupId() *string
	SetCoreAttributeNamesShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetCoreAttributeNamesShrink() *string
	SetCoreObjectIdsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetCoreObjectIdsShrink() *string
	SetCoreObjectType(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetCoreObjectType() *string
	SetDirectAnalysisViewsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetDirectAnalysisViewsShrink() *string
	SetDirectRelationsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetDirectRelationsShrink() *string
	SetExpectedScopeVersion(v int64) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetExpectedScopeVersion() *int64
	SetGraphName(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetGraphName() *string
	SetIndirectRelationsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetIndirectRelationsShrink() *string
	SetOpsUserCode(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetOpsUserId() *string
	SetScopeMode(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetScopeMode() *string
	SetTenantId(v string) *SetCollaborationGroupBusinessScopeShrinkRequest
	GetTenantId() *string
}

type SetCollaborationGroupBusinessScopeShrinkRequest struct {
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user through opsUserId or opsUserCode based on the application configuration.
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
	// The whitelist of technical names for the attributes of the core object.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["name","stage"]
	CoreAttributeNamesShrink *string `json:"coreAttributeNames,omitempty" xml:"coreAttributeNames,omitempty"`
	// For the specified mode, pass 1 to 200 distinct core object IDs. For the ALL mode, pass an empty array or omit this parameter.
	//
	// example:
	//
	// ["opp_1001"]
	CoreObjectIdsShrink *string `json:"coreObjectIds,omitempty" xml:"coreObjectIds,omitempty"`
	// The technical name of the core object type for the business scope.
	//
	// This parameter is required.
	//
	// example:
	//
	// opportunity
	CoreObjectType *string `json:"coreObjectType,omitempty" xml:"coreObjectType,omitempty"`
	// The directly associated analysis views. If omitted, this is processed as an empty list.
	//
	// example:
	//
	// [{"analysisName":"opportunity_summary","relationPath":["summarized_by"],"attributeNames":["name"]}]
	DirectAnalysisViewsShrink *string `json:"directAnalysisViews,omitempty" xml:"directAnalysisViews,omitempty"`
	// The direct association configurations. If omitted, this is processed as an empty list.
	//
	// example:
	//
	// [{"targetObjectType":"account","relationPath":["belongs_to"],"attributeNames":["name"]}]
	DirectRelationsShrink *string `json:"directRelations,omitempty" xml:"directRelations,omitempty"`
	// The current scope version. Pass 0 for the initial setup.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	ExpectedScopeVersion *int64 `json:"expectedScopeVersion,omitempty" xml:"expectedScopeVersion,omitempty"`
	// The technical name of the published semantic graph.
	//
	// This parameter is required.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The indirect association configurations. If omitted, this is processed as an empty list.
	//
	// example:
	//
	// [{"targetObjectType":"customer","viaObjectType":"account","relationPath":["belongs_to","managed_by"],"attributeNames":["name"]}]
	IndirectRelationsShrink *string `json:"indirectRelations,omitempty" xml:"indirectRelations,omitempty"`
	// The user code of the proxied user within the tenant. Used only when the application is configured to proxy by external user code.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. Used only when the application is configured to proxy by platform user ID.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The scope mode. Valid values:
	//
	// - SPECIFIED: specified objects.
	//
	// - ALL: all objects dynamically selected.
	//
	// This parameter is required.
	//
	// example:
	//
	// SPECIFIED
	ScopeMode *string `json:"scopeMode,omitempty" xml:"scopeMode,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If omitted, the valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s SetCollaborationGroupBusinessScopeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetCoreAttributeNamesShrink() *string {
	return s.CoreAttributeNamesShrink
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetCoreObjectIdsShrink() *string {
	return s.CoreObjectIdsShrink
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetCoreObjectType() *string {
	return s.CoreObjectType
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetDirectAnalysisViewsShrink() *string {
	return s.DirectAnalysisViewsShrink
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetDirectRelationsShrink() *string {
	return s.DirectRelationsShrink
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetExpectedScopeVersion() *int64 {
	return s.ExpectedScopeVersion
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetIndirectRelationsShrink() *string {
	return s.IndirectRelationsShrink
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetScopeMode() *string {
	return s.ScopeMode
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetAppToken(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetCollaborationGroupId(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetCoreAttributeNamesShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.CoreAttributeNamesShrink = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetCoreObjectIdsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.CoreObjectIdsShrink = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetCoreObjectType(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.CoreObjectType = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetDirectAnalysisViewsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.DirectAnalysisViewsShrink = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetDirectRelationsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.DirectRelationsShrink = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetExpectedScopeVersion(v int64) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.ExpectedScopeVersion = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetGraphName(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetIndirectRelationsShrink(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.IndirectRelationsShrink = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetOpsUserCode(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetOpsUserId(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetScopeMode(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.ScopeMode = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) SetTenantId(v string) *SetCollaborationGroupBusinessScopeShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
