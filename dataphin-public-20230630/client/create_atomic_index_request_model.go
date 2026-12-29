// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateAtomicIndexRequestCommand) *CreateAtomicIndexRequest
	GetCommand() *CreateAtomicIndexRequestCommand
	SetOpTenantId(v int64) *CreateAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateAtomicIndexRequest
	GetProjectId() *int64
}

type CreateAtomicIndexRequest struct {
	// Required. Pass as a JSON object. The following example uses an event fact table. Example: {"Name":"pay_amount","DisplayName":"Payment amount","BizEntityId":202,"DataType":"DOUBLE","Logics":[{"ModelId":301,"Expression":"SUM(amount)","IsAccSum":true}]}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *CreateAtomicIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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
	// Required. The positive integer ID of the destination project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexRequest) GetCommand() *CreateAtomicIndexRequestCommand {
	return s.Command
}

func (s *CreateAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateAtomicIndexRequest) SetCommand(v *CreateAtomicIndexRequestCommand) *CreateAtomicIndexRequest {
	s.Command = v
	return s
}

func (s *CreateAtomicIndexRequest) SetOpTenantId(v int64) *CreateAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateAtomicIndexRequest) SetOpUserId(v string) *CreateAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateAtomicIndexRequest) SetProjectId(v int64) *CreateAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateAtomicIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAtomicIndexRequestCommand struct {
	// Required. The ID of the online business object or business activity in the current business unit. Dimension tables are used when a business object is selected, and fact tables are used when a business activity is selected.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// Required. The data type of the metric result, such as BIGINT or DOUBLE. It must match the computing result and the project engine.
	//
	// This parameter is required.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// Optional. The business meaning of the metric.
	//
	// example:
	//
	// c21c3ac0aa
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. A non-empty Chinese name used for display in the product console and search by name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Integration test c21c3ac0aa
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Required. A non-empty array. Configure each time granularity only once. You must specify IsAccSum for each item, including false.
	//
	// This parameter is required.
	Logics []*CreateAtomicIndexRequestCommandLogics `json:"Logics,omitempty" xml:"Logics,omitempty" type:"Repeated"`
	// Optional. The business definition of the metric, such as "Calculated based on the actual paid amount of orders, excluding refunds". It is not used for execution.
	//
	// example:
	//
	// Total integration test amount
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
	// Required. The full English name. Use a unique English name that complies with naming conventions. Use the English name for subsequent expression references.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0aa
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateAtomicIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexRequestCommand) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *CreateAtomicIndexRequestCommand) GetDataType() *string {
	return s.DataType
}

func (s *CreateAtomicIndexRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateAtomicIndexRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateAtomicIndexRequestCommand) GetLogics() []*CreateAtomicIndexRequestCommandLogics {
	return s.Logics
}

func (s *CreateAtomicIndexRequestCommand) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *CreateAtomicIndexRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateAtomicIndexRequestCommand) SetBizEntityId(v int64) *CreateAtomicIndexRequestCommand {
	s.BizEntityId = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetDataType(v string) *CreateAtomicIndexRequestCommand {
	s.DataType = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetDescription(v string) *CreateAtomicIndexRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetDisplayName(v string) *CreateAtomicIndexRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetLogics(v []*CreateAtomicIndexRequestCommandLogics) *CreateAtomicIndexRequestCommand {
	s.Logics = v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetMetricDefinition(v string) *CreateAtomicIndexRequestCommand {
	s.MetricDefinition = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetName(v string) *CreateAtomicIndexRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) Validate() error {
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

type CreateAtomicIndexRequestCommandLogics struct {
	// Required. The computing expression based on the source field of this item, such as SUM(amount). Do not pass a complete SELECT statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUM(rpc_amount)
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Required for each computing logic. Pass a Boolean value of true or false to indicate whether the result can be accumulated. Do not omit this parameter instead of passing false.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// Required. Select the associated dimension table for a business object, and the associated fact table for a business activity. Pass the ID of a submitted logical table that you have view permissions for. Configure one logic for each time granularity. Streaming tables are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional for event fact tables. Required for process fact tables. Pass the ID of the submitted event time field of the table. Required for dimension tables and snapshot fact tables. Pass the ID of the statistical period identifier field and specify TimeFormat.
	//
	// example:
	//
	// 223393
	TimeColumnId *int64 `json:"TimeColumnId,omitempty" xml:"TimeColumnId,omitempty"`
	// Required for dimension tables and snapshot fact tables. Specify a time format that matches the data in TimeColumnId, such as yyyyMMdd. Optional for event and process fact tables.
	//
	// example:
	//
	// yyyy-MM-dd HH:mm:ss
	TimeFormat *string `json:"TimeFormat,omitempty" xml:"TimeFormat,omitempty"`
}

func (s CreateAtomicIndexRequestCommandLogics) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexRequestCommandLogics) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexRequestCommandLogics) GetExpression() *string {
	return s.Expression
}

func (s *CreateAtomicIndexRequestCommandLogics) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *CreateAtomicIndexRequestCommandLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *CreateAtomicIndexRequestCommandLogics) GetTimeColumnId() *int64 {
	return s.TimeColumnId
}

func (s *CreateAtomicIndexRequestCommandLogics) GetTimeFormat() *string {
	return s.TimeFormat
}

func (s *CreateAtomicIndexRequestCommandLogics) SetExpression(v string) *CreateAtomicIndexRequestCommandLogics {
	s.Expression = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetIsAccSum(v bool) *CreateAtomicIndexRequestCommandLogics {
	s.IsAccSum = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetModelId(v int64) *CreateAtomicIndexRequestCommandLogics {
	s.ModelId = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetTimeColumnId(v int64) *CreateAtomicIndexRequestCommandLogics {
	s.TimeColumnId = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetTimeFormat(v string) *CreateAtomicIndexRequestCommandLogics {
	s.TimeFormat = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) Validate() error {
	return dara.Validate(s)
}
