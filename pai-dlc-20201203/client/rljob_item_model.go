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
	// 算法
	//
	// example:
	//
	// grpo
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// 显示名
	//
	// example:
	//
	// swebench-lite-grpo-qwen27b
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// 创建时间（UTC RFC 3339）
	//
	// example:
	//
	// 2026-09-08T07:00:00Z
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// 结束时间（UTC RFC 3339）。与 DLC GetJob 一致：优先使用作业结束时间，缺失时使用停止时间；两者均缺失时不返回。排序使用同一取值规则。
	//
	// example:
	//
	// 2026-09-08T09:30:00Z
	GmtFinishTime *string `json:"GmtFinishTime,omitempty" xml:"GmtFinishTime,omitempty"`
	// 开始运行时间（UTC RFC 3339）
	//
	// example:
	//
	// 2026-09-08T07:05:00Z
	GmtRunningTime *string `json:"GmtRunningTime,omitempty" xml:"GmtRunningTime,omitempty"`
	// RLJob ID（必填，恒返回）
	//
	// example:
	//
	// dlc5yfk7eyg95lac
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// 作业类型：Train
	//
	// example:
	//
	// Train
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// 作业关联的模型名称与容器内路径。
	Models []*RLJobModelConfig `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// 原因码；独立字段，不得从 ReasonMessage 文本解析
	//
	// example:
	//
	// JobStoppedByUser
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// 原因描述
	//
	// example:
	//
	// Job is stopped by user.
	ReasonMessage *string `json:"ReasonMessage,omitempty" xml:"ReasonMessage,omitempty"`
	// 当前作业记录中持久化的作业级资源组/配额 ID，与 DLC GetJob 和 GetRLJob 一致，不是原始请求值。即使执行快照不可读，也从作业记录返回。
	//
	// example:
	//
	// dlc-quota
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// 采用已支持的 DLC JobSettings 字段子集。列表仅返回 Settings.Tags 中的当前作业标签；完整配置请使用 GetRLJob。
	//
	// example:
	//
	// {"Tags":{"rls.scene":"code-rl"}}
	Settings *RLJobSettings `json:"Settings,omitempty" xml:"Settings,omitempty"`
	// 作业状态；与 DLC ValidJobStatus 同词表：Creating / Queuing / Running / Stopping / Succeeded / Failed / Stopped
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 子状态，例如 Evaluating / WritingResults / EarlyStopped / Validating / Deleting / Archived
	//
	// example:
	//
	// Evaluating
	SubStatus *string `json:"SubStatus,omitempty" xml:"SubStatus,omitempty"`
	// 作业生效的训练与采样执行模式，ColocateSync 或 DisaggregateAsync。
	//
	// example:
	//
	// ColocateSync
	TrainerMode *string `json:"TrainerMode,omitempty" xml:"TrainerMode,omitempty"`
	// 提交作业的用户 ID，与 DLC 的 UserId 含义一致。
	//
	// example:
	//
	// 123456789
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// 工作空间 ID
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
