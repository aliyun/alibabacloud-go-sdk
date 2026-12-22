// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchCreateDerivedIndexesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *BatchCreateDerivedIndexesRequestCommand) *BatchCreateDerivedIndexesRequest
	GetCommand() *BatchCreateDerivedIndexesRequestCommand
	SetOpTenantId(v int64) *BatchCreateDerivedIndexesRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *BatchCreateDerivedIndexesRequest
	GetOpUserId() *string
	SetProjectId(v int64) *BatchCreateDerivedIndexesRequest
	GetProjectId() *int64
}

type BatchCreateDerivedIndexesRequest struct {
	// Required. The JSON object. The following example uses a common atomic metric and a business condition to calculate statistics across the entire table. Example: {"Items":[{"Name":"paid_amount_1d","DisplayName":"Payment amount in the last day","AtomicIndexId":501,"StatPeriodId":601,"Parents":[{"AtomicIndexId":501,"BizConditionId":701}]}]}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *BatchCreateDerivedIndexesRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s BatchCreateDerivedIndexesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesRequest) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesRequest) GetCommand() *BatchCreateDerivedIndexesRequestCommand {
	return s.Command
}

func (s *BatchCreateDerivedIndexesRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *BatchCreateDerivedIndexesRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *BatchCreateDerivedIndexesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *BatchCreateDerivedIndexesRequest) SetCommand(v *BatchCreateDerivedIndexesRequestCommand) *BatchCreateDerivedIndexesRequest {
	s.Command = v
	return s
}

func (s *BatchCreateDerivedIndexesRequest) SetOpTenantId(v int64) *BatchCreateDerivedIndexesRequest {
	s.OpTenantId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequest) SetOpUserId(v string) *BatchCreateDerivedIndexesRequest {
	s.OpUserId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequest) SetProjectId(v int64) *BatchCreateDerivedIndexesRequest {
	s.ProjectId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchCreateDerivedIndexesRequestCommand struct {
	// Required. The non-empty array of derived metric definitions. The array cannot contain null values. All items are written to the same project. Each item independently selects an atomic metric and a statistical period. The data type inherits the data type of the selected atomic metric. The results correspond to the input by array index.
	//
	// This parameter is required.
	Items []*BatchCreateDerivedIndexesRequestCommandItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
}

func (s BatchCreateDerivedIndexesRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesRequestCommand) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesRequestCommand) GetItems() []*BatchCreateDerivedIndexesRequestCommandItems {
	return s.Items
}

func (s *BatchCreateDerivedIndexesRequestCommand) SetItems(v []*BatchCreateDerivedIndexesRequestCommandItems) *BatchCreateDerivedIndexesRequestCommand {
	s.Items = v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommand) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchCreateDerivedIndexesRequestCommandItems struct {
	// Required. The ID of the submitted atomic metric to be calculated for this item. It must be consistent with the input parameter of GetDerivedIndexOptions. You can select a native or derived atomic metric.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Optional. The business meaning of the metric.
	//
	// example:
	//
	// c21c3ac0ad
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. The non-empty Chinese display name. It is used for display in the product console and for name-based search.
	//
	// This parameter is required.
	//
	// example:
	//
	// 联调c21c3ac0ad
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. The business definition description of the metric, such as "Calculated based on the actual payment amount of orders, excluding refunds". It is not used to execute calculations.
	//
	// example:
	//
	// Calculate the metric value for the last day by common dimension
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
	// Required. The full English name. Each derived metric must be named individually. Use different names within the same batch.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0ad
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Optional. The parent items. If omitted or set to [], it indicates full-table statistics without conditions. Fill in the items separately according to the sources returned by GetDerivedIndexOptions. When selecting dimensions, the dimension IDs and role sets of all sources must be consistent, but the statistical paths can be different.
	Parents []*BatchCreateDerivedIndexesRequestCommandItemsParents `json:"Parents,omitempty" xml:"Parents,omitempty" type:"Repeated"`
	// Required. The statistical period ID obtained from ListStatPeriods. It must be consistent with the period used to query candidate configurations for this item. Do not pass enumeration names such as DAY.
	//
	// This parameter is required.
	//
	// example:
	//
	// 120024
	StatPeriodId *int64 `json:"StatPeriodId,omitempty" xml:"StatPeriodId,omitempty"`
}

func (s BatchCreateDerivedIndexesRequestCommandItems) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesRequestCommandItems) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetDescription() *string {
	return s.Description
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetName() *string {
	return s.Name
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetParents() []*BatchCreateDerivedIndexesRequestCommandItemsParents {
	return s.Parents
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) GetStatPeriodId() *int64 {
	return s.StatPeriodId
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetAtomicIndexId(v int64) *BatchCreateDerivedIndexesRequestCommandItems {
	s.AtomicIndexId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetDescription(v string) *BatchCreateDerivedIndexesRequestCommandItems {
	s.Description = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetDisplayName(v string) *BatchCreateDerivedIndexesRequestCommandItems {
	s.DisplayName = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetMetricDefinition(v string) *BatchCreateDerivedIndexesRequestCommandItems {
	s.MetricDefinition = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetName(v string) *BatchCreateDerivedIndexesRequestCommandItems {
	s.Name = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetParents(v []*BatchCreateDerivedIndexesRequestCommandItemsParents) *BatchCreateDerivedIndexesRequestCommandItems {
	s.Parents = v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) SetStatPeriodId(v int64) *BatchCreateDerivedIndexesRequestCommandItems {
	s.StatPeriodId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItems) Validate() error {
	if s.Parents != nil {
		for _, item := range s.Parents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchCreateDerivedIndexesRequestCommandItemsParents struct {
	// Required for each source. The corresponding Parents[].AtomicIndexId returned by GetDerivedIndexOptions. The same source can only appear once. For derived atomic metrics, you must specify the actual source IDs separately.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Optional. The business condition ID. You can select at most one business condition for each source. You can only use the BizConditionId from the BizConditions list of the same source. If omitted, no condition is applied to the source.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// Optional. The dimensions. If omitted or set to [], it indicates that this source is not divided by dimension. For multiple sources, you must select the same combination of dimensions and roles. The same dimension and role cannot be repeated.
	Dimensions []*BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions `json:"Dimensions,omitempty" xml:"Dimensions,omitempty" type:"Repeated"`
}

func (s BatchCreateDerivedIndexesRequestCommandItemsParents) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesRequestCommandItemsParents) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) GetDimensions() []*BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions {
	return s.Dimensions
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) SetAtomicIndexId(v int64) *BatchCreateDerivedIndexesRequestCommandItemsParents {
	s.AtomicIndexId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) SetBizConditionId(v int64) *BatchCreateDerivedIndexesRequestCommandItemsParents {
	s.BizConditionId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) SetDimensions(v []*BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) *BatchCreateDerivedIndexesRequestCommandItemsParents {
	s.Dimensions = v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParents) Validate() error {
	if s.Dimensions != nil {
		for _, item := range s.Dimensions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions struct {
	// Required for each dimension. The dimension table ID, which is obtained from Dimensions[].ModelId of the current source.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional. The path. Copy Paths[].Path from the source as is. This parameter is required only when the path cannot be uniquely determined by ModelId and Role. Do not concatenate the path manually.
	//
	// example:
	//
	// fct_c21c3ac0af.dim_c21c3ac0an
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// Optional. The role. Use the original value of the corresponding Paths[].Role. Pass this parameter to eliminate ambiguity when a dimension has multiple roles. You cannot use the Chinese name of the role.
	//
	// example:
	//
	// dim_c21c3ac0an
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
}

func (s BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) GetModelId() *int64 {
	return s.ModelId
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) GetPath() *string {
	return s.Path
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) GetRole() *string {
	return s.Role
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) SetModelId(v int64) *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions {
	s.ModelId = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) SetPath(v string) *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions {
	s.Path = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) SetRole(v string) *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions {
	s.Role = &v
	return s
}

func (s *BatchCreateDerivedIndexesRequestCommandItemsParentsDimensions) Validate() error {
	return dara.Validate(s)
}
