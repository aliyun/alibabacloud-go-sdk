// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobItem interface {
	dara.Model
	String() string
	GoString() string
	SetAlgorithm(v string) *RLJobItem
	GetAlgorithm() *string
	SetDisplayName(v string) *RLJobItem
	GetDisplayName() *string
	SetGmtCreateTime(v string) *RLJobItem
	GetGmtCreateTime() *string
	SetGmtFinishTime(v string) *RLJobItem
	GetGmtFinishTime() *string
	SetGmtRunningTime(v string) *RLJobItem
	GetGmtRunningTime() *string
	SetJobId(v string) *RLJobItem
	GetJobId() *string
	SetJobType(v string) *RLJobItem
	GetJobType() *string
	SetModels(v []*RLJobModelConfig) *RLJobItem
	GetModels() []*RLJobModelConfig
	SetReasonCode(v string) *RLJobItem
	GetReasonCode() *string
	SetReasonMessage(v string) *RLJobItem
	GetReasonMessage() *string
	SetResourceId(v string) *RLJobItem
	GetResourceId() *string
	SetSettings(v *RLJobSettings) *RLJobItem
	GetSettings() *RLJobSettings
	SetStatus(v string) *RLJobItem
	GetStatus() *string
	SetSubStatus(v string) *RLJobItem
	GetSubStatus() *string
	SetTrainerMode(v string) *RLJobItem
	GetTrainerMode() *string
	SetUserId(v string) *RLJobItem
	GetUserId() *string
	SetWorkspaceId(v string) *RLJobItem
	GetWorkspaceId() *string
}

type RLJobItem struct {
	// The algorithm.
	//
	// example:
	//
	// grpo
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The display name.
	//
	// example:
	//
	// swebench-lite-grpo-qwen27b
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The creation time in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-09-08T07:00:00Z
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The completion time in UTC RFC 3339 format. Consistent with DLC GetJob, the job end time is used first. If missing, the stop time is used. If both are missing, this field is not returned. The same value rule is used for sorting.
	//
	// example:
	//
	// 2026-09-08T09:30:00Z
	GmtFinishTime *string `json:"GmtFinishTime,omitempty" xml:"GmtFinishTime,omitempty"`
	// The execution start time in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-09-08T07:05:00Z
	GmtRunningTime *string `json:"GmtRunningTime,omitempty" xml:"GmtRunningTime,omitempty"`
	// The RLJob ID. This field is required and always returned.
	//
	// example:
	//
	// dlc5yfk7eyg95lac
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The job type. Valid value: Train.
	//
	// example:
	//
	// Train
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The model names and container paths associated with the job.
	Models []*RLJobModelConfig `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// The reason code. This is an independent field and must not be parsed from the ReasonMessage text.
	//
	// example:
	//
	// JobStoppedByUser
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The reason description.
	//
	// example:
	//
	// Job is stopped by user.
	ReasonMessage *string `json:"ReasonMessage,omitempty" xml:"ReasonMessage,omitempty"`
	// The job-level resource group or quota ID persisted in the current job record. This is consistent with DLC GetJob and GetRLJob, and is not the original request value. It is returned from the job record even if the execution snapshot is unreadable.
	//
	// example:
	//
	// dlc-quota
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The job configuration summary. Uses a supported subset of DLC JobSettings fields. The list returns only the current job tags in Settings.Tags. For the complete configuration, call GetRLJob.
	//
	// example:
	//
	// {"Tags":{"rls.scene":"code-rl"}}
	Settings *RLJobSettings `json:"Settings,omitempty" xml:"Settings,omitempty"`
	// The job status. Uses the same vocabulary as DLC ValidJobStatus: Creating, Queuing, Running, Stopping, Succeeded, Failed, or Stopped.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The substatus. Valid values include Evaluating, WritingResults, EarlyStopped, Validating, Deleting, and Archived.
	//
	// example:
	//
	// Evaluating
	SubStatus *string `json:"SubStatus,omitempty" xml:"SubStatus,omitempty"`
	// The training and sampling execution mode that takes effect for the job. Valid values: ColocateSync and DisaggregateAsync.
	//
	// example:
	//
	// ColocateSync
	TrainerMode *string `json:"TrainerMode,omitempty" xml:"TrainerMode,omitempty"`
	// The ID of the user who submitted the job. This is consistent with the UserId in DLC.
	//
	// example:
	//
	// 123456789
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// ws-20210126170216-mtl37ge7gkvdz
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s RLJobItem) String() string {
	return dara.Prettify(s)
}

func (s RLJobItem) GoString() string {
	return s.String()
}

func (s *RLJobItem) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *RLJobItem) GetDisplayName() *string {
	return s.DisplayName
}

func (s *RLJobItem) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *RLJobItem) GetGmtFinishTime() *string {
	return s.GmtFinishTime
}

func (s *RLJobItem) GetGmtRunningTime() *string {
	return s.GmtRunningTime
}

func (s *RLJobItem) GetJobId() *string {
	return s.JobId
}

func (s *RLJobItem) GetJobType() *string {
	return s.JobType
}

func (s *RLJobItem) GetModels() []*RLJobModelConfig {
	return s.Models
}

func (s *RLJobItem) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *RLJobItem) GetReasonMessage() *string {
	return s.ReasonMessage
}

func (s *RLJobItem) GetResourceId() *string {
	return s.ResourceId
}

func (s *RLJobItem) GetSettings() *RLJobSettings {
	return s.Settings
}

func (s *RLJobItem) GetStatus() *string {
	return s.Status
}

func (s *RLJobItem) GetSubStatus() *string {
	return s.SubStatus
}

func (s *RLJobItem) GetTrainerMode() *string {
	return s.TrainerMode
}

func (s *RLJobItem) GetUserId() *string {
	return s.UserId
}

func (s *RLJobItem) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *RLJobItem) SetAlgorithm(v string) *RLJobItem {
	s.Algorithm = &v
	return s
}

func (s *RLJobItem) SetDisplayName(v string) *RLJobItem {
	s.DisplayName = &v
	return s
}

func (s *RLJobItem) SetGmtCreateTime(v string) *RLJobItem {
	s.GmtCreateTime = &v
	return s
}

func (s *RLJobItem) SetGmtFinishTime(v string) *RLJobItem {
	s.GmtFinishTime = &v
	return s
}

func (s *RLJobItem) SetGmtRunningTime(v string) *RLJobItem {
	s.GmtRunningTime = &v
	return s
}

func (s *RLJobItem) SetJobId(v string) *RLJobItem {
	s.JobId = &v
	return s
}

func (s *RLJobItem) SetJobType(v string) *RLJobItem {
	s.JobType = &v
	return s
}

func (s *RLJobItem) SetModels(v []*RLJobModelConfig) *RLJobItem {
	s.Models = v
	return s
}

func (s *RLJobItem) SetReasonCode(v string) *RLJobItem {
	s.ReasonCode = &v
	return s
}

func (s *RLJobItem) SetReasonMessage(v string) *RLJobItem {
	s.ReasonMessage = &v
	return s
}

func (s *RLJobItem) SetResourceId(v string) *RLJobItem {
	s.ResourceId = &v
	return s
}

func (s *RLJobItem) SetSettings(v *RLJobSettings) *RLJobItem {
	s.Settings = v
	return s
}

func (s *RLJobItem) SetStatus(v string) *RLJobItem {
	s.Status = &v
	return s
}

func (s *RLJobItem) SetSubStatus(v string) *RLJobItem {
	s.SubStatus = &v
	return s
}

func (s *RLJobItem) SetTrainerMode(v string) *RLJobItem {
	s.TrainerMode = &v
	return s
}

func (s *RLJobItem) SetUserId(v string) *RLJobItem {
	s.UserId = &v
	return s
}

func (s *RLJobItem) SetWorkspaceId(v string) *RLJobItem {
	s.WorkspaceId = &v
	return s
}

func (s *RLJobItem) Validate() error {
	if s.Models != nil {
		for _, item := range s.Models {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Settings != nil {
		if err := s.Settings.Validate(); err != nil {
			return err
		}
	}
	return nil
}
