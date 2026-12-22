// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *UpdateAtomicIndexRequest
	GetAtomicIndexId() *int64
	SetCommand(v *UpdateAtomicIndexRequestCommand) *UpdateAtomicIndexRequest
	GetCommand() *UpdateAtomicIndexRequestCommand
	SetOpTenantId(v int64) *UpdateAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateAtomicIndexRequest
	GetProjectId() *int64
}

type UpdateAtomicIndexRequest struct {
	// Required. The ID of the native atomic metric returned by CreateAtomicIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Required. Pass the value as a JSON object. Specify at least one item to be modified. Unpassed fields retain their original values. The following example uses an event fact table. Example: {"Logics":[{"ModelId":301,"Expression":"SUM(net_amount)","IsAccSum":true}]}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *UpdateAtomicIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s UpdateAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateAtomicIndexRequest) GetCommand() *UpdateAtomicIndexRequestCommand {
	return s.Command
}

func (s *UpdateAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateAtomicIndexRequest) SetAtomicIndexId(v int64) *UpdateAtomicIndexRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateAtomicIndexRequest) SetCommand(v *UpdateAtomicIndexRequestCommand) *UpdateAtomicIndexRequest {
	s.Command = v
	return s
}

func (s *UpdateAtomicIndexRequest) SetOpTenantId(v int64) *UpdateAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateAtomicIndexRequest) SetOpUserId(v string) *UpdateAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateAtomicIndexRequest) SetProjectId(v int64) *UpdateAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateAtomicIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAtomicIndexRequestCommand struct {
	// Optional. Cannot be blank if specified. The data type of the metric result, such as BIGINT or DOUBLE. It must match the calculation result and the project engine.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// Optional. The business meaning. If omitted, the current description is retained.
	//
	// example:
	//
	// c21c3ac0aa
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still retain other required parameters.
	//
	// example:
	//
	// Edit c21c3ac0aa
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. If omitted, the original value is retained. If provided, it must be non-empty and completely replace the logic for each time granularity. Configure each time granularity only once. You must specify IsAccSum for each item, including false.
	Logics []*UpdateAtomicIndexRequestCommandLogics `json:"Logics,omitempty" xml:"Logics,omitempty" type:"Repeated"`
	// Optional. The business caliber description of the metric, such as "Statistics based on the actual paid amount of orders, excluding refunds". It is not used for calculation.
	//
	// example:
	//
	// Count the number of records with non-null joint debugging amounts
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
}

func (s UpdateAtomicIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexRequestCommand) GetDataType() *string {
	return s.DataType
}

func (s *UpdateAtomicIndexRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateAtomicIndexRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateAtomicIndexRequestCommand) GetLogics() []*UpdateAtomicIndexRequestCommandLogics {
	return s.Logics
}

func (s *UpdateAtomicIndexRequestCommand) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *UpdateAtomicIndexRequestCommand) SetDataType(v string) *UpdateAtomicIndexRequestCommand {
	s.DataType = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommand) SetDescription(v string) *UpdateAtomicIndexRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommand) SetDisplayName(v string) *UpdateAtomicIndexRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommand) SetLogics(v []*UpdateAtomicIndexRequestCommandLogics) *UpdateAtomicIndexRequestCommand {
	s.Logics = v
	return s
}

func (s *UpdateAtomicIndexRequestCommand) SetMetricDefinition(v string) *UpdateAtomicIndexRequestCommand {
	s.MetricDefinition = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommand) Validate() error {
	if s.Logics != nil {
		for _, item := range s.Logics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateAtomicIndexRequestCommandLogics struct {
	// Required. The calculation expression based on the source field of this item, such as SUM(amount). Do not pass a complete SELECT statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// COUNT(rpc_amount)
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Required for each calculation logic. Pass the Boolean value true or false to specify whether the result can be accumulated. Do not omit this parameter instead of passing false.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// Required. For a business object, select its associated dimension table. For a business activity, select its associated fact table. Pass the ID of a submitted logical table that you have view permissions for. Configure one logic for each time granularity. Streaming tables are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional for event fact tables. Required for process fact tables. Pass the ID of the submitted event time field of the table. Required for dimension tables and snapshot fact tables. Pass the ID of the statistical period identifier field, and specify TimeFormat.
	//
	// example:
	//
	// 223393
	TimeColumnId *int64 `json:"TimeColumnId,omitempty" xml:"TimeColumnId,omitempty"`
	// Required for dimension tables and snapshot fact tables. Specify the time format consistent with the data in TimeColumnId, such as yyyyMMdd. Optional for event and process fact tables.
	//
	// example:
	//
	// yyyy-MM-dd HH:mm:ss
	TimeFormat *string `json:"TimeFormat,omitempty" xml:"TimeFormat,omitempty"`
}

func (s UpdateAtomicIndexRequestCommandLogics) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexRequestCommandLogics) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexRequestCommandLogics) GetExpression() *string {
	return s.Expression
}

func (s *UpdateAtomicIndexRequestCommandLogics) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *UpdateAtomicIndexRequestCommandLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateAtomicIndexRequestCommandLogics) GetTimeColumnId() *int64 {
	return s.TimeColumnId
}

func (s *UpdateAtomicIndexRequestCommandLogics) GetTimeFormat() *string {
	return s.TimeFormat
}

func (s *UpdateAtomicIndexRequestCommandLogics) SetExpression(v string) *UpdateAtomicIndexRequestCommandLogics {
	s.Expression = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommandLogics) SetIsAccSum(v bool) *UpdateAtomicIndexRequestCommandLogics {
	s.IsAccSum = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommandLogics) SetModelId(v int64) *UpdateAtomicIndexRequestCommandLogics {
	s.ModelId = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommandLogics) SetTimeColumnId(v int64) *UpdateAtomicIndexRequestCommandLogics {
	s.TimeColumnId = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommandLogics) SetTimeFormat(v string) *UpdateAtomicIndexRequestCommandLogics {
	s.TimeFormat = &v
	return s
}

func (s *UpdateAtomicIndexRequestCommandLogics) Validate() error {
	return dara.Validate(s)
}
