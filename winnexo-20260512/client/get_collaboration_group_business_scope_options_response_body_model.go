// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCollaborationGroupBusinessScopeOptionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttributeOptions(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetAttributeOptions() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions
	SetCode(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetCode() *string
	SetDirectAnalysisViews(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetDirectAnalysisViews() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews
	SetDirectRelations(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetDirectRelations() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations
	SetGraphs(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetGraphs() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs
	SetIndirectRelations(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetIndirectRelations() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations
	SetMessage(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetMessage() *string
	SetObjectTypes(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetObjectTypes() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes
	SetRequestId(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBody
	GetRequestId() *string
}

type GetCollaborationGroupBusinessScopeOptionsResponseBody struct {
	// The attribute candidates for the core object, selected direct relations, two-hop relations, and analysis views.
	//
	// example:
	//
	// [{"attributes":[{"disabledReason":null,"displayName":"Name","name":"name","readable":true}],"forbiddenCount":0,"selectedAttributeNames":["name"],"selectedCount":1,"targetDisplayName":"Opportunity","targetKind":"object_type","targetName":"opportunity","totalCount":10}]
	AttributeOptions []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions `json:"attributeOptions,omitempty" xml:"attributeOptions,omitempty" type:"Repeated"`
	// The business execution status code. The value is 200 if the call is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The analysis view candidates directly related to the core object.
	//
	// example:
	//
	// [{"analysisName":"opportunity_summary","displayName":"Opportunity Summary","relationPath":["summarized_by"]}]
	DirectAnalysisViews []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews `json:"directAnalysisViews,omitempty" xml:"directAnalysisViews,omitempty" type:"Repeated"`
	// The one-level direct relation candidates of the core object.
	//
	// example:
	//
	// [{"displayName":"Associated Customer","relationPath":["belongs_to"],"targetObjectType":"account"}]
	DirectRelations []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations `json:"directRelations,omitempty" xml:"directRelations,omitempty" type:"Repeated"`
	// The graphs that can be configured by the current administrator.
	//
	// example:
	//
	// [{"displayName":"Sales Graph","graphName":"sales_graph"}]
	Graphs []*GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs `json:"graphs,omitempty" xml:"graphs,omitempty" type:"Repeated"`
	// The two-hop candidates of the selected direct relations that can be further expanded.
	//
	// example:
	//
	// [{"displayName":"Customer Manager","relationPath":["belongs_to","managed_by"],"targetObjectType":"customer","viaObjectType":"account"}]
	IndirectRelations []*GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations `json:"indirectRelations,omitempty" xml:"indirectRelations,omitempty" type:"Repeated"`
	// The business result description. It contains the error message if the call fails.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The candidates that can be used as core object types.
	//
	// example:
	//
	// [{"allDisabledReason":null,"canSelectAll":true,"displayName":"Opportunity","name":"opportunity"}]
	ObjectTypes []*GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes `json:"objectTypes,omitempty" xml:"objectTypes,omitempty" type:"Repeated"`
	// The tracking ID of the request.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBody) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetAttributeOptions() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	return s.AttributeOptions
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetDirectAnalysisViews() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews {
	return s.DirectAnalysisViews
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetDirectRelations() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations {
	return s.DirectRelations
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetGraphs() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs {
	return s.Graphs
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetIndirectRelations() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations {
	return s.IndirectRelations
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetObjectTypes() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes {
	return s.ObjectTypes
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetAttributeOptions(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.AttributeOptions = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetCode(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.Code = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetDirectAnalysisViews(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.DirectAnalysisViews = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetDirectRelations(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.DirectRelations = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetGraphs(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.Graphs = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetIndirectRelations(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.IndirectRelations = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetMessage(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.Message = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetObjectTypes(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.ObjectTypes = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) SetRequestId(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBody) Validate() error {
	if s.AttributeOptions != nil {
		for _, item := range s.AttributeOptions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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
	if s.Graphs != nil {
		for _, item := range s.Graphs {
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
	if s.ObjectTypes != nil {
		for _, item := range s.ObjectTypes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions struct {
	// The attribute candidates for the target.
	//
	// example:
	//
	// [{"disabledReason":null,"displayName":"Name","name":"name","readable":true}]
	Attributes []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes `json:"attributes,omitempty" xml:"attributes,omitempty" type:"Repeated"`
	// The number of attributes for which you do not have read permissions.
	//
	// example:
	//
	// 0
	ForbiddenCount *int32 `json:"forbiddenCount,omitempty" xml:"forbiddenCount,omitempty"`
	// The default selected attributes. If a configuration is saved, this is the whitelist. If no configuration is saved, this includes all readable attributes.
	//
	// example:
	//
	// ["name","stage"]
	SelectedAttributeNames []*string `json:"selectedAttributeNames,omitempty" xml:"selectedAttributeNames,omitempty" type:"Repeated"`
	// The number of selected attributes.
	//
	// example:
	//
	// 1
	SelectedCount *int32 `json:"selectedCount,omitempty" xml:"selectedCount,omitempty"`
	// The display name of the target.
	//
	// example:
	//
	// Opportunity
	TargetDisplayName *string `json:"targetDisplayName,omitempty" xml:"targetDisplayName,omitempty"`
	// The target type. Valid values: object_type and analysis.
	//
	// example:
	//
	// object_type
	TargetKind *string `json:"targetKind,omitempty" xml:"targetKind,omitempty"`
	// The technical name of the target.
	//
	// example:
	//
	// opportunity
	TargetName *string `json:"targetName,omitempty" xml:"targetName,omitempty"`
	// The total number of attributes.
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetAttributes() []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes {
	return s.Attributes
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetForbiddenCount() *int32 {
	return s.ForbiddenCount
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetSelectedAttributeNames() []*string {
	return s.SelectedAttributeNames
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetSelectedCount() *int32 {
	return s.SelectedCount
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetTargetDisplayName() *string {
	return s.TargetDisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetTargetKind() *string {
	return s.TargetKind
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetTargetName() *string {
	return s.TargetName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetAttributes(v []*GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.Attributes = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetForbiddenCount(v int32) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.ForbiddenCount = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetSelectedAttributeNames(v []*string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.SelectedAttributeNames = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetSelectedCount(v int32) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.SelectedCount = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetTargetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.TargetDisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetTargetKind(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.TargetKind = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetTargetName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.TargetName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) SetTotalCount(v int32) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions {
	s.TotalCount = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptions) Validate() error {
	if s.Attributes != nil {
		for _, item := range s.Attributes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes struct {
	// The reason why the attribute cannot be selected. The value is null if the attribute is readable.
	//
	// example:
	//
	// NO_READ_PERMISSION
	DisabledReason *string `json:"disabledReason,omitempty" xml:"disabledReason,omitempty"`
	// The display name of the attribute.
	//
	// example:
	//
	// Name
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name of the attribute.
	//
	// example:
	//
	// name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Specifies whether the current administrator has read permissions on the attribute.
	//
	// example:
	//
	// true
	Readable *bool `json:"readable,omitempty" xml:"readable,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) GetDisabledReason() *string {
	return s.DisabledReason
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) GetName() *string {
	return s.Name
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) GetReadable() *bool {
	return s.Readable
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) SetDisabledReason(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes {
	s.DisabledReason = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) SetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes {
	s.DisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) SetName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes {
	s.Name = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) SetReadable(v bool) *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes {
	s.Readable = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyAttributeOptionsAttributes) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews struct {
	// The technical name of the analysis view.
	//
	// example:
	//
	// opportunity_summary
	AnalysisName *string `json:"analysisName,omitempty" xml:"analysisName,omitempty"`
	// The display name of the analysis view.
	//
	// example:
	//
	// Opportunity Summary
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name path of the relation from the core object to the analysis view.
	//
	// example:
	//
	// ["summarized_by"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) GetAnalysisName() *string {
	return s.AnalysisName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) SetAnalysisName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews {
	s.AnalysisName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) SetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews {
	s.DisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) SetRelationPath(v []*string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectAnalysisViews) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations struct {
	// The display name of the relation.
	//
	// example:
	//
	// Associated Customer
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name path of the one-hop relation starting from the core object.
	//
	// example:
	//
	// ["belongs_to"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
	// The technical name of the related object type.
	//
	// example:
	//
	// account
	TargetObjectType *string `json:"targetObjectType,omitempty" xml:"targetObjectType,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) SetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations {
	s.DisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) SetRelationPath(v []*string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) SetTargetObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyDirectRelations) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs struct {
	// The display name of the graph.
	//
	// example:
	//
	// Sales Graph
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name of the graph.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) GetGraphName() *string {
	return s.GraphName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) SetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs {
	s.DisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) SetGraphName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs {
	s.GraphName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyGraphs) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations struct {
	// The display name of the relation.
	//
	// example:
	//
	// Customer Manager
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name path of the two-hop relation starting from the core object.
	//
	// example:
	//
	// ["belongs_to","managed_by"]
	RelationPath []*string `json:"relationPath,omitempty" xml:"relationPath,omitempty" type:"Repeated"`
	// The technical name of the related object type.
	//
	// example:
	//
	// customer
	TargetObjectType *string `json:"targetObjectType,omitempty" xml:"targetObjectType,omitempty"`
	// The selected direct relation object type that the two-hop path passes through.
	//
	// example:
	//
	// account
	ViaObjectType *string `json:"viaObjectType,omitempty" xml:"viaObjectType,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) GetRelationPath() []*string {
	return s.RelationPath
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) GetTargetObjectType() *string {
	return s.TargetObjectType
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) GetViaObjectType() *string {
	return s.ViaObjectType
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) SetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations {
	s.DisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) SetRelationPath(v []*string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations {
	s.RelationPath = v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) SetTargetObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations {
	s.TargetObjectType = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) SetViaObjectType(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations {
	s.ViaObjectType = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyIndirectRelations) Validate() error {
	return dara.Validate(s)
}

type GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes struct {
	// The prompt when all data cannot be selected. The value is null if all data can be selected.
	//
	// example:
	//
	// You do not have permissions on all data of this object type
	AllDisabledReason *string `json:"allDisabledReason,omitempty" xml:"allDisabledReason,omitempty"`
	// Specifies whether you have permissions on all data of the object type.
	//
	// example:
	//
	// true
	CanSelectAll *bool `json:"canSelectAll,omitempty" xml:"canSelectAll,omitempty"`
	// The display name of the object type.
	//
	// example:
	//
	// Opportunity
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name of the object type.
	//
	// example:
	//
	// opportunity
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) String() string {
	return dara.Prettify(s)
}

func (s GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) GoString() string {
	return s.String()
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) GetAllDisabledReason() *string {
	return s.AllDisabledReason
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) GetCanSelectAll() *bool {
	return s.CanSelectAll
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) GetName() *string {
	return s.Name
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) SetAllDisabledReason(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes {
	s.AllDisabledReason = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) SetCanSelectAll(v bool) *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes {
	s.CanSelectAll = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) SetDisplayName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes {
	s.DisplayName = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) SetName(v string) *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes {
	s.Name = &v
	return s
}

func (s *GetCollaborationGroupBusinessScopeOptionsResponseBodyObjectTypes) Validate() error {
	return dara.Validate(s)
}
