// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *GetCollaborationGroupResponseBody
	GetAgentNames() []*string
	SetBusinessScope(v *GetCollaborationGroupResponseBodyBusinessScope) *GetCollaborationGroupResponseBody
	GetBusinessScope() *GetCollaborationGroupResponseBodyBusinessScope
	SetCode(v string) *GetCollaborationGroupResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *GetCollaborationGroupResponseBody
	GetCollaborationGroupId() *string
	SetGoal(v string) *GetCollaborationGroupResponseBody
	GetGoal() *string
	SetMessage(v string) *GetCollaborationGroupResponseBody
	GetMessage() *string
	SetName(v string) *GetCollaborationGroupResponseBody
	GetName() *string
	SetRequestId(v string) *GetCollaborationGroupResponseBody
	GetRequestId() *string
	SetScopeVersion(v int64) *GetCollaborationGroupResponseBody
	GetScopeVersion() *int64
	SetVersion(v int64) *GetCollaborationGroupResponseBody
	GetVersion() *int64
}

type GetCollaborationGroupResponseBody struct {
	// The complete list of technical names of digital workers in the current workspace.
	//
	// example:
	//
	// ["sales_assistant"]
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// The visible business scope configuration. This value is null if the scope is not configured.
	//
	// example:
	//
	// {"graphName":"sales_graph","coreObjectType":"opportunity","scopeMode":"SPECIFIED","coreObjectIds":["opp_1001"],"coreAttributeNames":["name","stage"],"directRelations":[{"targetObjectType":"account","relationPath":["belongs_to"],"attributeNames":["name"]}],"indirectRelations":[{"targetObjectType":"customer","viaObjectType":"account","relationPath":["belongs_to","managed_by"],"attributeNames":["name"]}],"directAnalysisViews":[{"analysisName":"opportunity_summary","relationPath":["summarized_by"],"attributeNames":["name"]}],"mappingStatus":"MAPPED","isComplete":true}
	BusinessScope *GetCollaborationGroupResponseBodyBusinessScope `json:"businessScope,omitempty" xml:"businessScope,omitempty" type:"Struct"`
	// The business status code. A string value of 200 is returned upon success. For failures, use the error code to identify the cause.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The ID of the collaboration workspace, such as cg_123456.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The goal of the current workspace. This value is empty if the goal is not set.
	//
	// example:
	//
	// Follow up on key opportunities weekly
	Goal *string `json:"goal,omitempty" xml:"goal,omitempty"`
	// The description of the business execution result. In case of failure, it includes a description to help the caller locate the cause.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The name of the current workspace.
	//
	// example:
	//
	// Sales collaboration workspace
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tracking ID of the request, which is used to troubleshoot call issues.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The current version of the scope configuration. The value is 0 if the scope is not configured.
	//
	// example:
	//
	// 1
	ScopeVersion *int64 `json:"scopeVersion,omitempty" xml:"scopeVersion,omitempty"`
	// The optimistic lock version of the workspace main table.
	//
	// example:
	//
	// 2
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetCollaborationGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupResponseBody) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupResponseBody) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *GetCollaborationGroupResponseBody) GetBusinessScope() *GetCollaborationGroupResponseBodyBusinessScope {
	return s.BusinessScope
}

func (s *GetCollaborationGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetCollaborationGroupResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetCollaborationGroupResponseBody) GetGoal() *string {
	return s.Goal
}

func (s *GetCollaborationGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCollaborationGroupResponseBody) GetName() *string {
	return s.Name
}

func (s *GetCollaborationGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCollaborationGroupResponseBody) GetScopeVersion() *int64 {
	return s.ScopeVersion
}

func (s *GetCollaborationGroupResponseBody) GetVersion() *int64 {
	return s.Version
}

func (s *GetCollaborationGroupResponseBody) SetAgentNames(v []*string) *GetCollaborationGroupResponseBody {
	s.AgentNames = v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetBusinessScope(v *GetCollaborationGroupResponseBodyBusinessScope) *GetCollaborationGroupResponseBody {
	s.BusinessScope = v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetCode(v string) *GetCollaborationGroupResponseBody {
	s.Code = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetCollaborationGroupId(v string) *GetCollaborationGroupResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetGoal(v string) *GetCollaborationGroupResponseBody {
	s.Goal = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetMessage(v string) *GetCollaborationGroupResponseBody {
	s.Message = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetName(v string) *GetCollaborationGroupResponseBody {
	s.Name = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetRequestId(v string) *GetCollaborationGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetScopeVersion(v int64) *GetCollaborationGroupResponseBody {
	s.ScopeVersion = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) SetVersion(v int64) *GetCollaborationGroupResponseBody {
	s.Version = &v
	return s
}

func (s *GetCollaborationGroupResponseBody) Validate() error {
	if s.BusinessScope != nil {
		if err := s.BusinessScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCollaborationGroupResponseBodyBusinessScope struct {
	// The whitelist of technical names for the attributes of the core object.
	//
	// example:
	//
	// ["name","stage"]
	CoreAttributeNames []*string `json:"coreAttributeNames,omitempty" xml:"coreAttributeNames,omitempty" type:"Repeated"`
	// In SPECIFIED mode, pass 1 to 200 distinct core object IDs. In ALL mode, pass an empty array or omit this parameter.
	//
	// example:
	//
	// ["opp_1001"]
	CoreObjectIds []*string `json:"coreObjectIds,omitempty" xml:"coreObjectIds,omitempty" type:"Repeated"`
	// The technical name of the core object type for the business scope.
	//
	// example:
	//
	// opportunity
	CoreObjectType *string `json:"coreObjectType,omitempty" xml:"coreObjectType,omitempty"`
	// The directly associated analysis views. If omitted, it is treated as an empty list.
	//
	// example:
	//
	// [{"analysisName":"opportunity_summary","relationPath":["summarized_by"],"attributeNames":["name"]}]
	DirectAnalysisViews []*GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews `json:"directAnalysisViews,omitempty" xml:"directAnalysisViews,omitempty" type:"Repeated"`
	// The direct association configuration. If omitted, it is treated as an empty list.
	//
	// example:
	//
	// [{"targetObjectType":"account","relationPath":["belongs_to"],"attributeNames":["name"]}]
	DirectRelations []*GetCollaborationGroupResponseBodyBusinessScopeDirectRelations `json:"directRelations,omitempty" xml:"directRelations,omitempty" type:"Repeated"`
	// The technical name of the published semantic graph.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The indirect association configuration. If omitted, it is treated as an empty list.
	//
	// example:
	//
	// [{"targetObjectType":"customer","viaObjectType":"account","relationPath":["belongs_to","managed_by"],"attributeNames":["name"]}]
	IndirectRelations []*GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations `json:"indirectRelations,omitempty" xml:"indirectRelations,omitempty" type:"Repeated"`
	// Indicates whether the scope can be fully read back. This can be used to construct a full save request.
	//
	// example:
	//
	// true
	IsComplete *bool `json:"isComplete,omitempty" xml:"isComplete,omitempty"`
	// The permission mapping status of the current configuration.
	//
	// example:
	//
	// MAPPED
	MappingStatus *string `json:"mappingStatus,omitempty" xml:"mappingStatus,omitempty"`
	// The scope mode. SPECIFIED indicates specified objects, and ALL indicates dynamically selecting all objects.
	//
	// example:
	//
	// SPECIFIED
	ScopeMode *string `json:"scopeMode,omitempty" xml:"scopeMode,omitempty"`
}

func (s GetCollaborationGroupResponseBodyBusinessScope) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupResponseBodyBusinessScope) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetCoreAttributeNames() []*string {
	return s.CoreAttributeNames
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetCoreObjectIds() []*string {
	return s.CoreObjectIds
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetCoreObjectType() *string {
	return s.CoreObjectType
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetDirectAnalysisViews() []*GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews {
	return s.DirectAnalysisViews
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetDirectRelations() []*GetCollaborationGroupResponseBodyBusinessScopeDirectRelations {
	return s.DirectRelations
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetGraphName() *string {
	return s.GraphName
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetIndirectRelations() []*GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations {
	return s.IndirectRelations
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetIsComplete() *bool {
	return s.IsComplete
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetMappingStatus() *string {
	return s.MappingStatus
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) GetScopeMode() *string {
	return s.ScopeMode
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetCoreAttributeNames(v []*string) *GetCollaborationGroupResponseBodyBusinessScope {
	s.CoreAttributeNames = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetCoreObjectIds(v []*string) *GetCollaborationGroupResponseBodyBusinessScope {
	s.CoreObjectIds = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetCoreObjectType(v string) *GetCollaborationGroupResponseBodyBusinessScope {
	s.CoreObjectType = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetDirectAnalysisViews(v []*GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) *GetCollaborationGroupResponseBodyBusinessScope {
	s.DirectAnalysisViews = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetDirectRelations(v []*GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) *GetCollaborationGroupResponseBodyBusinessScope {
	s.DirectRelations = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetGraphName(v string) *GetCollaborationGroupResponseBodyBusinessScope {
	s.GraphName = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetIndirectRelations(v []*GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) *GetCollaborationGroupResponseBodyBusinessScope {
	s.IndirectRelations = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetIsComplete(v bool) *GetCollaborationGroupResponseBodyBusinessScope {
	s.IsComplete = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetMappingStatus(v string) *GetCollaborationGroupResponseBodyBusinessScope {
	s.MappingStatus = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) SetScopeMode(v string) *GetCollaborationGroupResponseBodyBusinessScope {
	s.ScopeMode = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScope) Validate() error {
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

type GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews struct {
	// The technical name of the directly associated analysis view.
	//
	// example:
	//
	// opportunity_summary
	AnalysisName *string `json:"analysisName,omitempty" xml:"analysisName,omitempty"`
	// The technical names of the attributes that are allowed to be accessed in this analysis view.
	//
	// example:
	//
	// ["name"]
	AttributeNames []*string `json:"attributeNames,omitempty" xml:"attributeNames,omitempty" type:"Repeated"`
	// The technical name of the one-hop relationship from the core object to the analysis view.
	//
	// example:
	//
	// ["summarized_by"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
}

func (s GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) GetAnalysisName() *string {
	return s.AnalysisName
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) GetAttributeNames() []*string {
	return s.AttributeNames
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) SetAnalysisName(v string) *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews {
	s.AnalysisName = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) SetAttributeNames(v []*string) *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews {
	s.AttributeNames = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) SetRelationPath(v []*string) *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectAnalysisViews) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupResponseBodyBusinessScopeDirectRelations struct {
	// The technical names of the attributes that are allowed to be accessed for this target.
	//
	// example:
	//
	// ["name"]
	AttributeNames []*string `json:"attributeNames,omitempty" xml:"attributeNames,omitempty" type:"Repeated"`
	// The technical name of the one-hop relationship starting from the core object.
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

func (s GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) GetAttributeNames() []*string {
	return s.AttributeNames
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) SetAttributeNames(v []*string) *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations {
	s.AttributeNames = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) SetRelationPath(v []*string) *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) SetTargetObjectType(v string) *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeDirectRelations) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations struct {
	// The technical names of the attributes that are allowed to be accessed for this target.
	//
	// example:
	//
	// ["name"]
	AttributeNames []*string `json:"attributeNames,omitempty" xml:"attributeNames,omitempty" type:"Repeated"`
	// The technical name of the two-hop relationship starting from the core object and passing through an intermediate object.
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
	// The technical name of the intermediate object type that has been selected for direct association.
	//
	// example:
	//
	// account
	ViaObjectType *string `json:"viaObjectType,omitempty" xml:"viaObjectType,omitempty"`
}

func (s GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) GetAttributeNames() []*string {
	return s.AttributeNames
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) GetViaObjectType() *string {
	return s.ViaObjectType
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) SetAttributeNames(v []*string) *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations {
	s.AttributeNames = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) SetRelationPath(v []*string) *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) SetTargetObjectType(v string) *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) SetViaObjectType(v string) *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations {
	s.ViaObjectType = &v
	return s
}

func (s *GetCollaborationGroupResponseBodyBusinessScopeIndirectRelations) Validate() error {
	return dara.Validate(s)
}
