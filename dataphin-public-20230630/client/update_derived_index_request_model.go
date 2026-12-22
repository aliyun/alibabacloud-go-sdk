// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *UpdateDerivedIndexRequestCommand) *UpdateDerivedIndexRequest
	GetCommand() *UpdateDerivedIndexRequestCommand
	SetDerivedIndexId(v int64) *UpdateDerivedIndexRequest
	GetDerivedIndexId() *int64
	SetOpTenantId(v int64) *UpdateDerivedIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDerivedIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateDerivedIndexRequest
	GetProjectId() *int64
}

type UpdateDerivedIndexRequest struct {
	// Required. Pass this parameter as a JSON object. Specify at least one field to modify. Unspecified fields retain their original values. Example: {"MetricDefinition":"Statistics by actual paid amount"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	Command *UpdateDerivedIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// Required. The ID of a single automatically calculated derived metric. Obtain this value from Data.Items[].DerivedIndexId in the response of BatchCreateDerivedIndexes or from ListDerivedIndex.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223556
	DerivedIndexId *int64 `json:"DerivedIndexId,omitempty" xml:"DerivedIndexId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s UpdateDerivedIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexRequest) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexRequest) GetCommand() *UpdateDerivedIndexRequestCommand {
	return s.Command
}

func (s *UpdateDerivedIndexRequest) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *UpdateDerivedIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDerivedIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDerivedIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDerivedIndexRequest) SetCommand(v *UpdateDerivedIndexRequestCommand) *UpdateDerivedIndexRequest {
	s.Command = v
	return s
}

func (s *UpdateDerivedIndexRequest) SetDerivedIndexId(v int64) *UpdateDerivedIndexRequest {
	s.DerivedIndexId = &v
	return s
}

func (s *UpdateDerivedIndexRequest) SetOpTenantId(v int64) *UpdateDerivedIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDerivedIndexRequest) SetOpUserId(v string) *UpdateDerivedIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDerivedIndexRequest) SetProjectId(v int64) *UpdateDerivedIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDerivedIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDerivedIndexRequestCommand struct {
	// Optional. The business meaning of the metric. If omitted, the current description is retained. Maximum length: 1,000 characters.
	//
	// example:
	//
	// Debug c21c3ac0ad
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Optional. The new Chinese name. If you only modify the Chinese name, you must still provide other required parameters. Maximum length: 128 characters.
	//
	// example:
	//
	// Update c21c3ac0ad
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Optional. The business definition of the metric, such as "Statistics by actual paid amount of orders, excluding refunds". This field is not used for calculation. Maximum length: 1,000 characters.
	//
	// example:
	//
	// Definition c21c3ac0ad
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
	// Optional. If omitted, the original filters are retained. If provided, it replaces the filters for all sources. An empty array [] clears all filters, and sources not listed will also have their filters cleared. This does not change dimensions and statistical paths.
	Parents []*UpdateDerivedIndexRequestCommandParents `json:"Parents,omitempty" xml:"Parents,omitempty" type:"Repeated"`
	// Optional. Updates the existing scheduling configuration as needed. Omitted sub-fields retain their original values. You must provide at least one scheduling field to modify the schedule.
	Schedule *UpdateDerivedIndexRequestCommandSchedule `json:"Schedule,omitempty" xml:"Schedule,omitempty" type:"Struct"`
}

func (s UpdateDerivedIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateDerivedIndexRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateDerivedIndexRequestCommand) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *UpdateDerivedIndexRequestCommand) GetParents() []*UpdateDerivedIndexRequestCommandParents {
	return s.Parents
}

func (s *UpdateDerivedIndexRequestCommand) GetSchedule() *UpdateDerivedIndexRequestCommandSchedule {
	return s.Schedule
}

func (s *UpdateDerivedIndexRequestCommand) SetDescription(v string) *UpdateDerivedIndexRequestCommand {
	s.Description = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommand) SetDisplayName(v string) *UpdateDerivedIndexRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommand) SetMetricDefinition(v string) *UpdateDerivedIndexRequestCommand {
	s.MetricDefinition = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommand) SetParents(v []*UpdateDerivedIndexRequestCommandParents) *UpdateDerivedIndexRequestCommand {
	s.Parents = v
	return s
}

func (s *UpdateDerivedIndexRequestCommand) SetSchedule(v *UpdateDerivedIndexRequestCommandSchedule) *UpdateDerivedIndexRequestCommand {
	s.Schedule = v
	return s
}

func (s *UpdateDerivedIndexRequestCommand) Validate() error {
	if s.Parents != nil {
		for _, item := range s.Parents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Schedule != nil {
		if err := s.Schedule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDerivedIndexRequestCommandParents struct {
	// Required for each source. Pass the corresponding Parents[].AtomicIndexId returned by GetDerivedIndexOptions. Each source can appear only once. For derived atomic metrics, you must specify the actual source IDs separately.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// You can select at most one business filter for each source. You can only use a BizConditionId from the BizConditions list of the same source. If Parents is provided, leaving this field empty or omitting the source clears its original filter.
	//
	// example:
	//
	// 223544
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
}

func (s UpdateDerivedIndexRequestCommandParents) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexRequestCommandParents) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexRequestCommandParents) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateDerivedIndexRequestCommandParents) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateDerivedIndexRequestCommandParents) SetAtomicIndexId(v int64) *UpdateDerivedIndexRequestCommandParents {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommandParents) SetBizConditionId(v int64) *UpdateDerivedIndexRequestCommandParents {
	s.BizConditionId = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommandParents) Validate() error {
	return dara.Validate(s)
}

type UpdateDerivedIndexRequestCommandSchedule struct {
	// Optional. The cron expression for scheduling the derived metric. It must match the scheduling period set in this request. If the period is not modified, it must match the original period. If omitted, the original expression is retained.
	//
	// example:
	//
	// 0 0 0 	- 	- ?
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// Optional. The scheduling period of the derived metric. Valid values:
	//
	// - DAILY: Daily.
	//
	// - HOURLY: Hourly.
	//
	// - MINUTELY: Minutely.
	//
	// When adjusting the period, you must also provide a CronExpression that matches the new period. If omitted, the original period is retained.
	//
	// example:
	//
	// DAILY
	ScheduleIntervalType *string `json:"ScheduleIntervalType,omitempty" xml:"ScheduleIntervalType,omitempty"`
}

func (s UpdateDerivedIndexRequestCommandSchedule) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexRequestCommandSchedule) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexRequestCommandSchedule) GetCronExpression() *string {
	return s.CronExpression
}

func (s *UpdateDerivedIndexRequestCommandSchedule) GetScheduleIntervalType() *string {
	return s.ScheduleIntervalType
}

func (s *UpdateDerivedIndexRequestCommandSchedule) SetCronExpression(v string) *UpdateDerivedIndexRequestCommandSchedule {
	s.CronExpression = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommandSchedule) SetScheduleIntervalType(v string) *UpdateDerivedIndexRequestCommandSchedule {
	s.ScheduleIntervalType = &v
	return s
}

func (s *UpdateDerivedIndexRequestCommandSchedule) Validate() error {
	return dara.Validate(s)
}
