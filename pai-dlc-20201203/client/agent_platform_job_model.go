// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAgentPlatformJob interface {
	dara.Model
	String() string
	GoString() string
	SetAgentJobId(v string) *AgentPlatformJob
	GetAgentJobId() *string
	SetAttempt(v int64) *AgentPlatformJob
	GetAttempt() *int64
	SetCreatedAt(v string) *AgentPlatformJob
	GetCreatedAt() *string
	SetDurationMs(v int64) *AgentPlatformJob
	GetDurationMs() *int64
	SetFinishedAt(v string) *AgentPlatformJob
	GetFinishedAt() *string
	SetInstanceId(v string) *AgentPlatformJob
	GetInstanceId() *string
	SetJobId(v string) *AgentPlatformJob
	GetJobId() *string
	SetSandboxId(v string) *AgentPlatformJob
	GetSandboxId() *string
	SetSandboxInfo(v *AgentSandboxInfo) *AgentPlatformJob
	GetSandboxInfo() *AgentSandboxInfo
	SetStatus(v string) *AgentPlatformJob
	GetStatus() *string
	SetTags(v []*string) *AgentPlatformJob
	GetTags() []*string
	SetTemplate(v string) *AgentPlatformJob
	GetTemplate() *string
}

type AgentPlatformJob struct {
	// The AP task ID.
	//
	// example:
	//
	// agent-job-example
	AgentJobId *string `json:"AgentJobId,omitempty" xml:"AgentJobId,omitempty"`
	// The current task attempt number.
	//
	// example:
	//
	// 0
	Attempt *int64 `json:"Attempt,omitempty" xml:"Attempt,omitempty"`
	// The creation time in UTC RFC3339 format.
	//
	// example:
	//
	// 2026-10-30T06:00:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The execution duration of the current attempt in milliseconds. This value is returned only when the task is in a terminal state and both the completion time and duration are valid. Otherwise, the value is null.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1250
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// The completion time in UTC RFC3339 format. Null if the task is not in a terminal state or the completion time is invalid.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-10-30T06:00:01.250Z
	FinishedAt *string `json:"FinishedAt,omitempty" xml:"FinishedAt,omitempty"`
	// The AP task instance ID.
	//
	// example:
	//
	// sample-001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the DLC job to which the task belongs.
	//
	// example:
	//
	// dlc5yfk7eyg95lac
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The sandbox ID of the current attempt. Null if no matching information is available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// sandbox-example
	SandboxId *string `json:"SandboxId,omitempty" xml:"SandboxId,omitempty"`
	// The sandbox resource summary of the current attempt. Null if no matching information is available.
	//
	// if can be null:
	// true
	SandboxInfo *AgentSandboxInfo `json:"SandboxInfo,omitempty" xml:"SandboxInfo,omitempty"`
	// The AP task status.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The AP task labels, returned in their original content and order. If missing, null, or an empty array, an empty array [] is returned.
	//
	// example:
	//
	// ["scenario:swe"]
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The AP template name.
	//
	// example:
	//
	// swe-bench
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
}

func (s AgentPlatformJob) String() string {
	return dara.Prettify(s)
}

func (s AgentPlatformJob) GoString() string {
	return s.String()
}

func (s *AgentPlatformJob) GetAgentJobId() *string {
	return s.AgentJobId
}

func (s *AgentPlatformJob) GetAttempt() *int64 {
	return s.Attempt
}

func (s *AgentPlatformJob) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *AgentPlatformJob) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *AgentPlatformJob) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *AgentPlatformJob) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AgentPlatformJob) GetJobId() *string {
	return s.JobId
}

func (s *AgentPlatformJob) GetSandboxId() *string {
	return s.SandboxId
}

func (s *AgentPlatformJob) GetSandboxInfo() *AgentSandboxInfo {
	return s.SandboxInfo
}

func (s *AgentPlatformJob) GetStatus() *string {
	return s.Status
}

func (s *AgentPlatformJob) GetTags() []*string {
	return s.Tags
}

func (s *AgentPlatformJob) GetTemplate() *string {
	return s.Template
}

func (s *AgentPlatformJob) SetAgentJobId(v string) *AgentPlatformJob {
	s.AgentJobId = &v
	return s
}

func (s *AgentPlatformJob) SetAttempt(v int64) *AgentPlatformJob {
	s.Attempt = &v
	return s
}

func (s *AgentPlatformJob) SetCreatedAt(v string) *AgentPlatformJob {
	s.CreatedAt = &v
	return s
}

func (s *AgentPlatformJob) SetDurationMs(v int64) *AgentPlatformJob {
	s.DurationMs = &v
	return s
}

func (s *AgentPlatformJob) SetFinishedAt(v string) *AgentPlatformJob {
	s.FinishedAt = &v
	return s
}

func (s *AgentPlatformJob) SetInstanceId(v string) *AgentPlatformJob {
	s.InstanceId = &v
	return s
}

func (s *AgentPlatformJob) SetJobId(v string) *AgentPlatformJob {
	s.JobId = &v
	return s
}

func (s *AgentPlatformJob) SetSandboxId(v string) *AgentPlatformJob {
	s.SandboxId = &v
	return s
}

func (s *AgentPlatformJob) SetSandboxInfo(v *AgentSandboxInfo) *AgentPlatformJob {
	s.SandboxInfo = v
	return s
}

func (s *AgentPlatformJob) SetStatus(v string) *AgentPlatformJob {
	s.Status = &v
	return s
}

func (s *AgentPlatformJob) SetTags(v []*string) *AgentPlatformJob {
	s.Tags = v
	return s
}

func (s *AgentPlatformJob) SetTemplate(v string) *AgentPlatformJob {
	s.Template = &v
	return s
}

func (s *AgentPlatformJob) Validate() error {
	if s.SandboxInfo != nil {
		if err := s.SandboxInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}
