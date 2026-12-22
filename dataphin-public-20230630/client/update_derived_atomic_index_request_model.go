// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *UpdateDerivedAtomicIndexRequest
	GetAtomicIndexId() *int64
	SetCommand(v *UpdateDerivedAtomicIndexRequestCommand) *UpdateDerivedAtomicIndexRequest
	GetCommand() *UpdateDerivedAtomicIndexRequestCommand
	SetOpTenantId(v int64) *UpdateDerivedAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDerivedAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateDerivedAtomicIndexRequest
	GetProjectId() *int64
}

type UpdateDerivedAtomicIndexRequest struct {
	// Required. The ID of the derived atomic metric returned by CreateDerivedAtomicIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223538
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Required. Pass a JSON object. Specify at least one field to modify. Unspecified fields retain their original values. Example: {"Expression":"pay_amount / pay_order_count"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *UpdateDerivedAtomicIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s UpdateDerivedAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *UpdateDerivedAtomicIndexRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateDerivedAtomicIndexRequest) GetCommand() *UpdateDerivedAtomicIndexRequestCommand {
	return s.Command
}

func (s *UpdateDerivedAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDerivedAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDerivedAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDerivedAtomicIndexRequest) SetAtomicIndexId(v int64) *UpdateDerivedAtomicIndexRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequest) SetCommand(v *UpdateDerivedAtomicIndexRequestCommand) *UpdateDerivedAtomicIndexRequest {
	s.Command = v
	return s
}

func (s *UpdateDerivedAtomicIndexRequest) SetOpTenantId(v int64) *UpdateDerivedAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequest) SetOpUserId(v string) *UpdateDerivedAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequest) SetProjectId(v int64) *UpdateDerivedAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDerivedAtomicIndexRequestCommand struct {
	// Optional. If omitted, the original data domain is retained. Pass the ID of the data domain in the business unit to which the target project belongs. Do not pass the project or business unit ID.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// Optional. Cannot be empty if specified. The data type of the metric result, such as BIGINT or DOUBLE. Must match the calculation result and the project engine.
	//
	// example:
	//
	// DOUBLE
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// Optional. The business meaning. If omitted, the current description is retained.
	//
	// example:
	//
	// c21c3ac0ab
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still provide other required parameters.
	//
	// example:
	//
	// Edit c21c3ac0ab
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. If omitted, the original formula is retained. Write the formula using the English names of submitted atomic metrics in the same business unit, such as pay_amount / pay_order_count. Reference at least one metric. Do not pass @ID, the metric itself, or unsubmitted metrics.
	//
	// example:
	//
	// c21c3ac0aa / 10
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Optional. The business definition of the metric, such as "Calculated based on the actual paid amount of orders, excluding refunds". Not used for calculation.
	//
	// example:
	//
	// Divide the value of atomic metric c21c3ac0aa by 10
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
}

func (s UpdateDerivedAtomicIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedAtomicIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateDerivedAtomicIndexRequestCommand) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *UpdateDerivedAtomicIndexRequestCommand) GetDataType() *string {
	return s.DataType
}

func (s *UpdateDerivedAtomicIndexRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateDerivedAtomicIndexRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateDerivedAtomicIndexRequestCommand) GetExpression() *string {
	return s.Expression
}

func (s *UpdateDerivedAtomicIndexRequestCommand) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *UpdateDerivedAtomicIndexRequestCommand) SetDataDomainId(v int64) *UpdateDerivedAtomicIndexRequestCommand {
	s.DataDomainId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequestCommand) SetDataType(v string) *UpdateDerivedAtomicIndexRequestCommand {
	s.DataType = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequestCommand) SetDescription(v string) *UpdateDerivedAtomicIndexRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequestCommand) SetDisplayName(v string) *UpdateDerivedAtomicIndexRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequestCommand) SetExpression(v string) *UpdateDerivedAtomicIndexRequestCommand {
	s.Expression = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequestCommand) SetMetricDefinition(v string) *UpdateDerivedAtomicIndexRequestCommand {
	s.MetricDefinition = &v
	return s
}

func (s *UpdateDerivedAtomicIndexRequestCommand) Validate() error {
	return dara.Validate(s)
}
