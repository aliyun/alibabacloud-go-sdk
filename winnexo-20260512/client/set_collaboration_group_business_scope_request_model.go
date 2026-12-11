// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCollaborationGroupBusinessScopeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SetCollaborationGroupBusinessScopeRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *SetCollaborationGroupBusinessScopeRequest
	GetCollaborationGroupId() *string
	SetCoreAttributeNames(v []*string) *SetCollaborationGroupBusinessScopeRequest
	GetCoreAttributeNames() []*string
	SetCoreObjectIds(v []*string) *SetCollaborationGroupBusinessScopeRequest
	GetCoreObjectIds() []*string
	SetCoreObjectType(v string) *SetCollaborationGroupBusinessScopeRequest
	GetCoreObjectType() *string
	SetDirectAnalysisViews(v []*SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) *SetCollaborationGroupBusinessScopeRequest
	GetDirectAnalysisViews() []*SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews
	SetDirectRelations(v []*SetCollaborationGroupBusinessScopeRequestDirectRelations) *SetCollaborationGroupBusinessScopeRequest
	GetDirectRelations() []*SetCollaborationGroupBusinessScopeRequestDirectRelations
	SetExpectedScopeVersion(v int64) *SetCollaborationGroupBusinessScopeRequest
	GetExpectedScopeVersion() *int64
	SetGraphName(v string) *SetCollaborationGroupBusinessScopeRequest
	GetGraphName() *string
	SetIndirectRelations(v []*SetCollaborationGroupBusinessScopeRequestIndirectRelations) *SetCollaborationGroupBusinessScopeRequest
	GetIndirectRelations() []*SetCollaborationGroupBusinessScopeRequestIndirectRelations
	SetOpsUserCode(v string) *SetCollaborationGroupBusinessScopeRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SetCollaborationGroupBusinessScopeRequest
	GetOpsUserId() *string
	SetScopeMode(v string) *SetCollaborationGroupBusinessScopeRequest
	GetScopeMode() *string
	SetTenantId(v string) *SetCollaborationGroupBusinessScopeRequest
	GetTenantId() *string
}

type SetCollaborationGroupBusinessScopeRequest struct {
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
	CoreAttributeNames []*string `json:"coreAttributeNames,omitempty" xml:"coreAttributeNames,omitempty" type:"Repeated"`
	// For the specified mode, pass 1 to 200 distinct core object IDs. For the ALL mode, pass an empty array or omit this parameter.
	//
	// example:
	//
	// ["opp_1001"]
	CoreObjectIds []*string `json:"coreObjectIds,omitempty" xml:"coreObjectIds,omitempty" type:"Repeated"`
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
	DirectAnalysisViews []*SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews `json:"directAnalysisViews,omitempty" xml:"directAnalysisViews,omitempty" type:"Repeated"`
	// The direct association configurations. If omitted, this is processed as an empty list.
	//
	// example:
	//
	// [{"targetObjectType":"account","relationPath":["belongs_to"],"attributeNames":["name"]}]
	DirectRelations []*SetCollaborationGroupBusinessScopeRequestDirectRelations `json:"directRelations,omitempty" xml:"directRelations,omitempty" type:"Repeated"`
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
	IndirectRelations []*SetCollaborationGroupBusinessScopeRequestIndirectRelations `json:"indirectRelations,omitempty" xml:"indirectRelations,omitempty" type:"Repeated"`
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

func (s SetCollaborationGroupBusinessScopeRequest) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeRequest) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetCoreAttributeNames() []*string {
	return s.CoreAttributeNames
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetCoreObjectIds() []*string {
	return s.CoreObjectIds
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetCoreObjectType() *string {
	return s.CoreObjectType
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetDirectAnalysisViews() []*SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews {
	return s.DirectAnalysisViews
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetDirectRelations() []*SetCollaborationGroupBusinessScopeRequestDirectRelations {
	return s.DirectRelations
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetExpectedScopeVersion() *int64 {
	return s.ExpectedScopeVersion
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetIndirectRelations() []*SetCollaborationGroupBusinessScopeRequestIndirectRelations {
	return s.IndirectRelations
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetScopeMode() *string {
	return s.ScopeMode
}

func (s *SetCollaborationGroupBusinessScopeRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetAppToken(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.AppToken = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetCollaborationGroupId(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetCoreAttributeNames(v []*string) *SetCollaborationGroupBusinessScopeRequest {
	s.CoreAttributeNames = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetCoreObjectIds(v []*string) *SetCollaborationGroupBusinessScopeRequest {
	s.CoreObjectIds = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetCoreObjectType(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.CoreObjectType = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetDirectAnalysisViews(v []*SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) *SetCollaborationGroupBusinessScopeRequest {
	s.DirectAnalysisViews = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetDirectRelations(v []*SetCollaborationGroupBusinessScopeRequestDirectRelations) *SetCollaborationGroupBusinessScopeRequest {
	s.DirectRelations = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetExpectedScopeVersion(v int64) *SetCollaborationGroupBusinessScopeRequest {
	s.ExpectedScopeVersion = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetGraphName(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.GraphName = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetIndirectRelations(v []*SetCollaborationGroupBusinessScopeRequestIndirectRelations) *SetCollaborationGroupBusinessScopeRequest {
	s.IndirectRelations = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetOpsUserCode(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetOpsUserId(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.OpsUserId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetScopeMode(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.ScopeMode = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) SetTenantId(v string) *SetCollaborationGroupBusinessScopeRequest {
	s.TenantId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequest) Validate() error {
	if s.DirectAnalysisViews != nil {
		for _, item := range s.DirectAnalysisViews {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DirectRelations != nil {
		for _, item := range s.DirectRelations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.IndirectRelations != nil {
		for _, item := range s.IndirectRelations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews struct {
	// The technical name of the directly associated analysis view.
	//
	// example:
	//
	// opportunity_summary
	AnalysisName *string `json:"analysisName,omitempty" xml:"analysisName,omitempty"`
	// The technical names of the attributes that are allowed to be accessed in this analysis view.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["name"]
	AttributeNames []*string `json:"attributeNames,omitempty" xml:"attributeNames,omitempty" type:"Repeated"`
	// The technical name of the one-hop relation path from the core object to the analysis view.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["summarized_by"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
}

func (s SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) GetAnalysisName() *string {
	return s.AnalysisName
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) GetAttributeNames() []*string {
	return s.AttributeNames
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) SetAnalysisName(v string) *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews {
	s.AnalysisName = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) SetAttributeNames(v []*string) *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews {
	s.AttributeNames = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) SetRelationPath(v []*string) *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews {
	s.RelationPath = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectAnalysisViews) Validate() error {
	return dara.Validate(s)
}

type SetCollaborationGroupBusinessScopeRequestDirectRelations struct {
	// The technical names of the attributes that are allowed to be accessed for this target.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["name"]
	AttributeNames []*string `json:"attributeNames,omitempty" xml:"attributeNames,omitempty" type:"Repeated"`
	// The technical name of the one-hop relation starting from the core object.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["belongs_to"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
	// The technical name of the directly associated object type.
	//
	// example:
	//
	// customer
	TargetObjectType *string `json:"targetObjectType,omitempty" xml:"targetObjectType,omitempty"`
}

func (s SetCollaborationGroupBusinessScopeRequestDirectRelations) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeRequestDirectRelations) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) GetAttributeNames() []*string {
	return s.AttributeNames
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) SetAttributeNames(v []*string) *SetCollaborationGroupBusinessScopeRequestDirectRelations {
	s.AttributeNames = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) SetRelationPath(v []*string) *SetCollaborationGroupBusinessScopeRequestDirectRelations {
	s.RelationPath = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) SetTargetObjectType(v string) *SetCollaborationGroupBusinessScopeRequestDirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestDirectRelations) Validate() error {
	return dara.Validate(s)
}

type SetCollaborationGroupBusinessScopeRequestIndirectRelations struct {
	// The technical names of the attributes that are allowed to be accessed for this target.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["name"]
	AttributeNames []*string `json:"attributeNames,omitempty" xml:"attributeNames,omitempty" type:"Repeated"`
	// The technical name of the two-hop relation starting from the core object and passing through an intermediate object.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["belongs_to","managed_by"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
	// The technical name of the indirectly associated object type.
	//
	// example:
	//
	// customer
	TargetObjectType *string `json:"targetObjectType,omitempty" xml:"targetObjectType,omitempty"`
	// The technical name of the intermediate object type that is selected for direct association.
	//
	// example:
	//
	// account
	ViaObjectType *string `json:"viaObjectType,omitempty" xml:"viaObjectType,omitempty"`
}

func (s SetCollaborationGroupBusinessScopeRequestIndirectRelations) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeRequestIndirectRelations) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) GetAttributeNames() []*string {
	return s.AttributeNames
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) GetViaObjectType() *string {
	return s.ViaObjectType
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) SetAttributeNames(v []*string) *SetCollaborationGroupBusinessScopeRequestIndirectRelations {
	s.AttributeNames = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) SetRelationPath(v []*string) *SetCollaborationGroupBusinessScopeRequestIndirectRelations {
	s.RelationPath = v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) SetTargetObjectType(v string) *SetCollaborationGroupBusinessScopeRequestIndirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) SetViaObjectType(v string) *SetCollaborationGroupBusinessScopeRequestIndirectRelations {
	s.ViaObjectType = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeRequestIndirectRelations) Validate() error {
	return dara.Validate(s)
}
