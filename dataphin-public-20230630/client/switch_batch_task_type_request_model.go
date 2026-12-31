// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchBatchTaskTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *SwitchBatchTaskTypeRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SwitchBatchTaskTypeRequest
	GetOpUserId() *string
	SetSwitchCommand(v *SwitchBatchTaskTypeRequestSwitchCommand) *SwitchBatchTaskTypeRequest
	GetSwitchCommand() *SwitchBatchTaskTypeRequestSwitchCommand
}

type SwitchBatchTaskTypeRequest struct {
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
	// The command to switch the offline task type.
	SwitchCommand *SwitchBatchTaskTypeRequestSwitchCommand `json:"SwitchCommand,omitempty" xml:"SwitchCommand,omitempty" type:"Struct"`
}

func (s SwitchBatchTaskTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s SwitchBatchTaskTypeRequest) GoString() string {
	return s.String()
}

func (s *SwitchBatchTaskTypeRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SwitchBatchTaskTypeRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SwitchBatchTaskTypeRequest) GetSwitchCommand() *SwitchBatchTaskTypeRequestSwitchCommand {
	return s.SwitchCommand
}

func (s *SwitchBatchTaskTypeRequest) SetOpTenantId(v int64) *SwitchBatchTaskTypeRequest {
	s.OpTenantId = &v
	return s
}

func (s *SwitchBatchTaskTypeRequest) SetOpUserId(v string) *SwitchBatchTaskTypeRequest {
	s.OpUserId = &v
	return s
}

func (s *SwitchBatchTaskTypeRequest) SetSwitchCommand(v *SwitchBatchTaskTypeRequestSwitchCommand) *SwitchBatchTaskTypeRequest {
	s.SwitchCommand = v
	return s
}

func (s *SwitchBatchTaskTypeRequest) Validate() error {
	if s.SwitchCommand != nil {
		if err := s.SwitchCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SwitchBatchTaskTypeRequestSwitchCommand struct {
	// The ID of the file in the folder tree to which the node belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7176758077577280
	FileId *int64 `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The project ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7128268454335680
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The target task type. Valid values:
	//
	// - 1: Scheduled task.
	//
	// - 3: Manual task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TargetScheduleType *int32 `json:"TargetScheduleType,omitempty" xml:"TargetScheduleType,omitempty"`
}

func (s SwitchBatchTaskTypeRequestSwitchCommand) String() string {
	return dara.Prettify(s)
}

func (s SwitchBatchTaskTypeRequestSwitchCommand) GoString() string {
	return s.String()
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) GetFileId() *int64 {
	return s.FileId
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) GetTargetScheduleType() *int32 {
	return s.TargetScheduleType
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) SetFileId(v int64) *SwitchBatchTaskTypeRequestSwitchCommand {
	s.FileId = &v
	return s
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) SetProjectId(v int64) *SwitchBatchTaskTypeRequestSwitchCommand {
	s.ProjectId = &v
	return s
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) SetTargetScheduleType(v int32) *SwitchBatchTaskTypeRequestSwitchCommand {
	s.TargetScheduleType = &v
	return s
}

func (s *SwitchBatchTaskTypeRequestSwitchCommand) Validate() error {
	return dara.Validate(s)
}
