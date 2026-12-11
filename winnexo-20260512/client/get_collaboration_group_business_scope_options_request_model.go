// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupBusinessScopeOptionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetCollaborationGroupId() *string
	SetCoreObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetCoreObjectType() *string
	SetDirectRelations(v []*GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetDirectRelations() []*GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations
	SetGraphName(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetGraphName() *string
	SetIncludeAttributeOptions(v bool) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetIncludeAttributeOptions() *bool
	SetOpsUserCode(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetCollaborationGroupBusinessScopeOptionsRequest
	GetTenantId() *string
}

type GetCollaborationGroupBusinessScopeOptionsRequest struct {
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
	DirectRelations []*GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations `json:"directRelations,omitempty" xml:"directRelations,omitempty" type:"Repeated"`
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

func (s GetCollaborationGroupBusinessScopeOptionsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsRequest) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetCoreObjectType() *string {
	return s.CoreObjectType
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetDirectRelations() []*GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations {
	return s.DirectRelations
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetIncludeAttributeOptions() *bool {
	return s.IncludeAttributeOptions
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetAppToken(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.AppToken = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetCollaborationGroupId(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetCoreObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.CoreObjectType = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetDirectRelations(v []*GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.DirectRelations = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetGraphName(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.GraphName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetIncludeAttributeOptions(v bool) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.IncludeAttributeOptions = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetOpsUserCode(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetOpsUserId(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) SetTenantId(v string) *GetCollaborationGroupBusinessScopeOptionsRequest {
	s.TenantId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequest) Validate() error {
	if s.DirectRelations != nil {
		for _, item := range s.DirectRelations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations struct {
	// The technical name of the one-hop relation starting from the core object. It must be exactly one hop.
	//
	// example:
	//
	// ["belongs_to"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
	// The technical name of the directly related object type.
	//
	// example:
	//
	// account
	TargetObjectType *string `json:"targetObjectType,omitempty" xml:"targetObjectType,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) SetRelationPath(v []*string) *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) SetTargetObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsRequestDirectRelations) Validate() error {
	return dara.Validate(s)
}
