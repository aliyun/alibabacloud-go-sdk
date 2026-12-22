// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDerivedAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateDerivedAtomicIndexRequestCommand) *CreateDerivedAtomicIndexRequest
	GetCommand() *CreateDerivedAtomicIndexRequestCommand
	SetOpTenantId(v int64) *CreateDerivedAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateDerivedAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateDerivedAtomicIndexRequest
	GetProjectId() *int64
}

type CreateDerivedAtomicIndexRequest struct {
	// Required. Pass a JSON object. Example: {"Name":"avg_payment","DisplayName":"Average payment amount","DataType":"DOUBLE","DataDomainId":401,"Expression":"pay_amount / pay_order_count"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *CreateDerivedAtomicIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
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

func (s CreateDerivedAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDerivedAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *CreateDerivedAtomicIndexRequest) GetCommand() *CreateDerivedAtomicIndexRequestCommand {
	return s.Command
}

func (s *CreateDerivedAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateDerivedAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateDerivedAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateDerivedAtomicIndexRequest) SetCommand(v *CreateDerivedAtomicIndexRequestCommand) *CreateDerivedAtomicIndexRequest {
	s.Command = v
	return s
}

func (s *CreateDerivedAtomicIndexRequest) SetOpTenantId(v int64) *CreateDerivedAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequest) SetOpUserId(v string) *CreateDerivedAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequest) SetProjectId(v int64) *CreateDerivedAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDerivedAtomicIndexRequestCommand struct {
	// Required. The ID of the data domain in the business unit to which the target project belongs. Do not pass the project ID or business unit ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 214510
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// Required. The data type of the metric result, such as BIGINT or DOUBLE. It must match the computing result and the project engine.
	//
	// This parameter is required.
	//
	// example:
	//
	// DOUBLE
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// Optional. The business meaning of the metric.
	//
	// example:
	//
	// c21c3ac0ab
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Required. The non-empty Chinese name. It is used for display in the product console and for name-based search.
	//
	// This parameter is required.
	//
	// example:
	//
	// Integration testing c21c3ac0ab
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Required. The formula written by using the English names of submitted atomic metrics in the same business unit, such as pay_amount / pay_order_count. Reference at least one metric. Do not pass @ID, the metric itself, or unsubmitted metrics.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0aa / 100
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// Optional. The business definition of the metric, such as "Calculated based on the actual paid amount of orders, excluding refunds". It is not used for computation.
	//
	// example:
	//
	// Divide the value of atomic metric c21c3ac0aa by 100
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
	// Required. The complete English name. Use a unique English name that complies with the naming conventions. The English name is used for subsequent expression references.
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0ab
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateDerivedAtomicIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateDerivedAtomicIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetDataType() *string {
	return s.DataType
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetExpression() *string {
	return s.Expression
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *CreateDerivedAtomicIndexRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetDataDomainId(v int64) *CreateDerivedAtomicIndexRequestCommand {
	s.DataDomainId = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetDataType(v string) *CreateDerivedAtomicIndexRequestCommand {
	s.DataType = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetDescription(v string) *CreateDerivedAtomicIndexRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetDisplayName(v string) *CreateDerivedAtomicIndexRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetExpression(v string) *CreateDerivedAtomicIndexRequestCommand {
	s.Expression = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetMetricDefinition(v string) *CreateDerivedAtomicIndexRequestCommand {
	s.MetricDefinition = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) SetName(v string) *CreateDerivedAtomicIndexRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateDerivedAtomicIndexRequestCommand) Validate() error {
	return dara.Validate(s)
}
