// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAssignQualityRuleOfAllRuleScopeSchedulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssignCommand(v *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) *AssignQualityRuleOfAllRuleScopeSchedulesRequest
	GetAssignCommand() *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand
	SetOpTenantId(v int64) *AssignQualityRuleOfAllRuleScopeSchedulesRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *AssignQualityRuleOfAllRuleScopeSchedulesRequest
	GetOpUserId() *string
}

type AssignQualityRuleOfAllRuleScopeSchedulesRequest struct {
	// The binding assignment command.
	//
	// This parameter is required.
	AssignCommand *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand `json:"AssignCommand,omitempty" xml:"AssignCommand,omitempty" type:"Struct"`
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
}

func (s AssignQualityRuleOfAllRuleScopeSchedulesRequest) String() string {
	return dara.Prettify(s)
}

func (s AssignQualityRuleOfAllRuleScopeSchedulesRequest) GoString() string {
	return s.String()
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) GetAssignCommand() *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand {
	return s.AssignCommand
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) SetAssignCommand(v *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) *AssignQualityRuleOfAllRuleScopeSchedulesRequest {
	s.AssignCommand = v
	return s
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) SetOpTenantId(v int64) *AssignQualityRuleOfAllRuleScopeSchedulesRequest {
	s.OpTenantId = &v
	return s
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) SetOpUserId(v string) *AssignQualityRuleOfAllRuleScopeSchedulesRequest {
	s.OpUserId = &v
	return s
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequest) Validate() error {
	if s.AssignCommand != nil {
		if err := s.AssignCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand struct {
	// The rule IDs.
	//
	// This parameter is required.
	RuleIdList []*int64 `json:"RuleIdList,omitempty" xml:"RuleIdList,omitempty" type:"Repeated"`
	// The schedule IDs.
	//
	// This parameter is required.
	ScheduleIdList []*int64 `json:"ScheduleIdList,omitempty" xml:"ScheduleIdList,omitempty" type:"Repeated"`
	// The monitored object ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 948193027
	WatchId *int64 `json:"WatchId,omitempty" xml:"WatchId,omitempty"`
}

func (s AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) String() string {
	return dara.Prettify(s)
}

func (s AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) GoString() string {
	return s.String()
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) GetRuleIdList() []*int64 {
	return s.RuleIdList
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) GetScheduleIdList() []*int64 {
	return s.ScheduleIdList
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) GetWatchId() *int64 {
	return s.WatchId
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) SetRuleIdList(v []*int64) *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand {
	s.RuleIdList = v
	return s
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) SetScheduleIdList(v []*int64) *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand {
	s.ScheduleIdList = v
	return s
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) SetWatchId(v int64) *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand {
	s.WatchId = &v
	return s
}

func (s *AssignQualityRuleOfAllRuleScopeSchedulesRequestAssignCommand) Validate() error {
	return dara.Validate(s)
}
