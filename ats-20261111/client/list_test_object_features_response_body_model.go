// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectFeaturesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTestObjectFeaturesResponseBodyData) *ListTestObjectFeaturesResponseBody
	GetData() *ListTestObjectFeaturesResponseBodyData
	SetRequestId(v string) *ListTestObjectFeaturesResponseBody
	GetRequestId() *string
}

type ListTestObjectFeaturesResponseBody struct {
	// This parameter is required.
	Data *ListTestObjectFeaturesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListTestObjectFeaturesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBody) GetData() *ListTestObjectFeaturesResponseBodyData {
	return s.Data
}

func (s *ListTestObjectFeaturesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTestObjectFeaturesResponseBody) SetData(v *ListTestObjectFeaturesResponseBodyData) *ListTestObjectFeaturesResponseBody {
	s.Data = v
	return s
}

func (s *ListTestObjectFeaturesResponseBody) SetRequestId(v string) *ListTestObjectFeaturesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectFeaturesResponseBodyData struct {
	// This parameter is required.
	CatalogRevision *int64 `json:"CatalogRevision,omitempty" xml:"CatalogRevision,omitempty"`
	// missing 表示对象尚无地图。current、stale、invalidated 表示已有地图的来源状态；empty、rebuild_required、unknown 分别表示空地图、需要重建、无法核验。
	//
	// This parameter is required.
	FeatureMapStatus *string `json:"FeatureMapStatus,omitempty" xml:"FeatureMapStatus,omitempty"`
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// This parameter is required.
	Items []*ListTestObjectFeaturesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 本页最多返回的条数，默认 20。
	//
	// This parameter is required.
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// This parameter is required.
	Modules []*ListTestObjectFeaturesResponseBodyDataModules `json:"Modules,omitempty" xml:"Modules,omitempty" type:"Repeated"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListTestObjectFeaturesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyData) GetCatalogRevision() *int64 {
	return s.CatalogRevision
}

func (s *ListTestObjectFeaturesResponseBodyData) GetFeatureMapStatus() *string {
	return s.FeatureMapStatus
}

func (s *ListTestObjectFeaturesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListTestObjectFeaturesResponseBodyData) GetItems() []*ListTestObjectFeaturesResponseBodyDataItems {
	return s.Items
}

func (s *ListTestObjectFeaturesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectFeaturesResponseBodyData) GetModules() []*ListTestObjectFeaturesResponseBodyDataModules {
	return s.Modules
}

func (s *ListTestObjectFeaturesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectFeaturesResponseBodyData) SetCatalogRevision(v int64) *ListTestObjectFeaturesResponseBodyData {
	s.CatalogRevision = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) SetFeatureMapStatus(v string) *ListTestObjectFeaturesResponseBodyData {
	s.FeatureMapStatus = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) SetHasMore(v bool) *ListTestObjectFeaturesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) SetItems(v []*ListTestObjectFeaturesResponseBodyDataItems) *ListTestObjectFeaturesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) SetMaxResults(v int32) *ListTestObjectFeaturesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) SetModules(v []*ListTestObjectFeaturesResponseBodyDataModules) *ListTestObjectFeaturesResponseBodyData {
	s.Modules = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) SetNextToken(v string) *ListTestObjectFeaturesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Modules != nil {
		for _, item := range s.Modules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTestObjectFeaturesResponseBodyDataItems struct {
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 功能目录中的模块 UUID。
	//
	// This parameter is required.
	ModuleId *string `json:"ModuleId,omitempty" xml:"ModuleId,omitempty"`
	// This parameter is required.
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// This parameter is required.
	Position *int64 `json:"Position,omitempty" xml:"Position,omitempty"`
	// This parameter is required.
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 当前对象目标类型下的功能适用范围。
	//
	// This parameter is required.
	TargetScope *ListTestObjectFeaturesResponseBodyDataItemsTargetScope `json:"TargetScope,omitempty" xml:"TargetScope,omitempty" type:"Struct"`
}

func (s ListTestObjectFeaturesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetId() *string {
	return s.Id
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetModuleId() *string {
	return s.ModuleId
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetPosition() *int64 {
	return s.Position
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetRevision() *int64 {
	return s.Revision
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) GetTargetScope() *ListTestObjectFeaturesResponseBodyDataItemsTargetScope {
	return s.TargetScope
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetDescription(v string) *ListTestObjectFeaturesResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetId(v string) *ListTestObjectFeaturesResponseBodyDataItems {
	s.Id = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetModuleId(v string) *ListTestObjectFeaturesResponseBodyDataItems {
	s.ModuleId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetName(v string) *ListTestObjectFeaturesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetPosition(v int64) *ListTestObjectFeaturesResponseBodyDataItems {
	s.Position = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetRevision(v int64) *ListTestObjectFeaturesResponseBodyDataItems {
	s.Revision = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) SetTargetScope(v *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) *ListTestObjectFeaturesResponseBodyDataItems {
	s.TargetScope = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItems) Validate() error {
	if s.TargetScope != nil {
		if err := s.TargetScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectFeaturesResponseBodyDataItemsTargetScope struct {
	Apis      []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis      `json:"Apis,omitempty" xml:"Apis,omitempty" type:"Repeated"`
	ConfigIds []*string                                                          `json:"ConfigIds,omitempty" xml:"ConfigIds,omitempty" type:"Repeated"`
	Scenarios []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios `json:"Scenarios,omitempty" xml:"Scenarios,omitempty" type:"Repeated"`
	TargetIds []*string                                                          `json:"TargetIds,omitempty" xml:"TargetIds,omitempty" type:"Repeated"`
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScope) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScope) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) GetApis() []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	return s.Apis
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) GetConfigIds() []*string {
	return s.ConfigIds
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) GetScenarios() []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	return s.Scenarios
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) GetTargetIds() []*string {
	return s.TargetIds
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) SetApis(v []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) *ListTestObjectFeaturesResponseBodyDataItemsTargetScope {
	s.Apis = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) SetConfigIds(v []*string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScope {
	s.ConfigIds = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) SetScenarios(v []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) *ListTestObjectFeaturesResponseBodyDataItemsTargetScope {
	s.Scenarios = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) SetTargetIds(v []*string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScope {
	s.TargetIds = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScope) Validate() error {
	if s.Apis != nil {
		for _, item := range s.Apis {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Scenarios != nil {
		for _, item := range s.Scenarios {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis struct {
	AccessConfigKey *string `json:"AccessConfigKey,omitempty" xml:"AccessConfigKey,omitempty"`
	ConfigId        *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	DocumentedOnly  *bool   `json:"DocumentedOnly,omitempty" xml:"DocumentedOnly,omitempty"`
	// This parameter is required.
	Method      *string `json:"Method,omitempty" xml:"Method,omitempty"`
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// This parameter is required.
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// 对象下活动测试目标 UUID。
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetAccessConfigKey() *string {
	return s.AccessConfigKey
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetConfigId() *string {
	return s.ConfigId
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetDocumentedOnly() *bool {
	return s.DocumentedOnly
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetMethod() *string {
	return s.Method
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetOperationId() *string {
	return s.OperationId
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetPath() *string {
	return s.Path
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) GetTargetId() *string {
	return s.TargetId
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetAccessConfigKey(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.AccessConfigKey = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetConfigId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.ConfigId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetDocumentedOnly(v bool) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.DocumentedOnly = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetMethod(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.Method = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetOperationId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.OperationId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetPath(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.Path = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) SetTargetId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis {
	s.TargetId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeApis) Validate() error {
	return dara.Validate(s)
}

type ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios struct {
	Constraints []*string `json:"Constraints,omitempty" xml:"Constraints,omitempty" type:"Repeated"`
	Expected    *string   `json:"Expected,omitempty" xml:"Expected,omitempty"`
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	Name               *string                                                                      `json:"Name,omitempty" xml:"Name,omitempty"`
	Operations         []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations `json:"Operations,omitempty" xml:"Operations,omitempty" type:"Repeated"`
	RequiredAssertions []*string                                                                    `json:"RequiredAssertions,omitempty" xml:"RequiredAssertions,omitempty" type:"Repeated"`
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GetConstraints() []*string {
	return s.Constraints
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GetExpected() *string {
	return s.Expected
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GetId() *string {
	return s.Id
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GetName() *string {
	return s.Name
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GetOperations() []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	return s.Operations
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) GetRequiredAssertions() []*string {
	return s.RequiredAssertions
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) SetConstraints(v []*string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	s.Constraints = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) SetExpected(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	s.Expected = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) SetId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	s.Id = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) SetName(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	s.Name = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) SetOperations(v []*ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	s.Operations = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) SetRequiredAssertions(v []*string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios {
	s.RequiredAssertions = v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenarios) Validate() error {
	if s.Operations != nil {
		for _, item := range s.Operations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations struct {
	AccessConfigKey *string `json:"AccessConfigKey,omitempty" xml:"AccessConfigKey,omitempty"`
	ConfigId        *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	DocumentedOnly  *bool   `json:"DocumentedOnly,omitempty" xml:"DocumentedOnly,omitempty"`
	// This parameter is required.
	Method      *string `json:"Method,omitempty" xml:"Method,omitempty"`
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// This parameter is required.
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// 对象下活动测试目标 UUID。
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetAccessConfigKey() *string {
	return s.AccessConfigKey
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetConfigId() *string {
	return s.ConfigId
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetDocumentedOnly() *bool {
	return s.DocumentedOnly
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetMethod() *string {
	return s.Method
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetOperationId() *string {
	return s.OperationId
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetPath() *string {
	return s.Path
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) GetTargetId() *string {
	return s.TargetId
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetAccessConfigKey(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.AccessConfigKey = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetConfigId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.ConfigId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetDocumentedOnly(v bool) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.DocumentedOnly = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetMethod(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.Method = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetOperationId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.OperationId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetPath(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.Path = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) SetTargetId(v string) *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations {
	s.TargetId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataItemsTargetScopeScenariosOperations) Validate() error {
	return dara.Validate(s)
}

type ListTestObjectFeaturesResponseBodyDataModules struct {
	// This parameter is required.
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter is required.
	Name           *string `json:"Name,omitempty" xml:"Name,omitempty"`
	ParentModuleId *string `json:"ParentModuleId,omitempty" xml:"ParentModuleId,omitempty"`
	// This parameter is required.
	Position *int64 `json:"Position,omitempty" xml:"Position,omitempty"`
}

func (s ListTestObjectFeaturesResponseBodyDataModules) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponseBodyDataModules) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) GetId() *string {
	return s.Id
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) GetName() *string {
	return s.Name
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) GetParentModuleId() *string {
	return s.ParentModuleId
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) GetPosition() *int64 {
	return s.Position
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) SetId(v string) *ListTestObjectFeaturesResponseBodyDataModules {
	s.Id = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) SetName(v string) *ListTestObjectFeaturesResponseBodyDataModules {
	s.Name = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) SetParentModuleId(v string) *ListTestObjectFeaturesResponseBodyDataModules {
	s.ParentModuleId = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) SetPosition(v int64) *ListTestObjectFeaturesResponseBodyDataModules {
	s.Position = &v
	return s
}

func (s *ListTestObjectFeaturesResponseBodyDataModules) Validate() error {
	return dara.Validate(s)
}
