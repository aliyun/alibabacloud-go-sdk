// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGym interface {
	dara.Model
	String() string
	GoString() string
	SetActions(v []*GymAction) *Gym
	GetActions() []*GymAction
	SetAssets(v *GymAssets) *Gym
	GetAssets() *GymAssets
	SetConfig(v map[string]interface{}) *Gym
	GetConfig() map[string]interface{}
	SetCreateTime(v string) *Gym
	GetCreateTime() *string
	SetDescription(v string) *Gym
	GetDescription() *string
	SetDesiredState(v string) *Gym
	GetDesiredState() *string
	SetDisplayName(v string) *Gym
	GetDisplayName() *string
	SetGymId(v string) *Gym
	GetGymId() *string
	SetHealthCode(v string) *Gym
	GetHealthCode() *string
	SetLastSeenAt(v string) *Gym
	GetLastSeenAt() *string
	SetMaxConcurrency(v int64) *Gym
	GetMaxConcurrency() *int64
	SetOccupancy(v string) *Gym
	GetOccupancy() *string
	SetOccupiedBy(v string) *Gym
	GetOccupiedBy() *string
	SetRuntimeInfo(v map[string]interface{}) *Gym
	GetRuntimeInfo() map[string]interface{}
	SetStatus(v string) *Gym
	GetStatus() *string
	SetType(v string) *Gym
	GetType() *string
	SetUpdateTime(v string) *Gym
	GetUpdateTime() *string
}

type Gym struct {
	// The list of recent gym action records in descending order of update time. This corresponds to InvokeGymAction. ListGyms omits the params and result fields of each action.
	//
	// example:
	//
	// [{"action":"smoke","status":"passed","triggerId":"smoke-001"}]
	Actions []*GymAction `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// The gym assets. This field is returned only when includeAssets is set to true in GetGym. The prompt and skill bodies share a 1.5 MiB budget.
	//
	// example:
	//
	// {"prompts":[{"assetId":"prompt-system","name":"system.md","targetId":"prompts/system.md","content":"请回答用户的问题。"}],"skills":[],"truncated":false}
	Assets *GymAssets `json:"assets,omitempty" xml:"assets,omitempty" type:"Struct"`
	// The type-specific extended configuration, merged by explicit subfields.
	//
	// example:
	//
	// {}
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The time when the resource was created in ISO 8601 format. The original value is retained upon the first binding.
	//
	// example:
	//
	// 2026-11-30T08:45:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the gym, which can be up to 512 characters in length.
	//
	// example:
	//
	// Linux gym for the Q&A bot
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The desired O&M state. Valid values: active, draining, and disabled.
	//
	// example:
	//
	// active
	DesiredState *string `json:"desiredState,omitempty" xml:"desiredState,omitempty"`
	// The display name of the gym, which must be 1 to 128 characters in length.
	//
	// example:
	//
	// Q&A bot gym
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The gym ID, which is an immutable canonical lowercase UUIDv4 after creation.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440001
	GymId *string `json:"gymId,omitempty" xml:"gymId,omitempty"`
	// The health diagnostic code. This value is an empty string when the gym is healthy and ready.
	//
	// example:
	//
	// missing_python
	HealthCode *string `json:"healthCode,omitempty" xml:"healthCode,omitempty"`
	// The time of the last heartbeat in ISO 8601 format. This field is omitted if the gym has not been registered for the first time.
	//
	// example:
	//
	// 2026-11-30T08:45:00Z
	LastSeenAt *string `json:"lastSeenAt,omitempty" xml:"lastSeenAt,omitempty"`
	// The maximum number of parallel items per run reported by the client gym.yaml file. This parameter is read-only. The value is 0 if the gym is not registered.
	//
	// example:
	//
	// 4
	MaxConcurrency *int64 `json:"maxConcurrency,omitempty" xml:"maxConcurrency,omitempty"`
	// The occupancy status. Valid values: idle, busy, and needs_restore.
	//
	// example:
	//
	// idle
	Occupancy *string `json:"occupancy,omitempty" xml:"occupancy,omitempty"`
	// The identifier of the entity that currently occupies the gym, such as a run ID. This value is an empty string when the gym is idle.
	//
	// example:
	//
	// run_9c314b73e1af55a0
	OccupiedBy *string `json:"occupiedBy,omitempty" xml:"occupiedBy,omitempty"`
	// The read-only runtime and observation information interpreted by the gym type, such as the client version, resource metrics, and in-flight execution progress reported by local_gym. Unreported fields are omitted.
	//
	// example:
	//
	// {"clientVersion":"0.4.0","protocolVersion":"v1","keyEnrolled":true}
	RuntimeInfo map[string]interface{} `json:"runtimeInfo,omitempty" xml:"runtimeInfo,omitempty"`
	// The running status. Valid values: pending, online, degraded, and offline. If the gym is online but fails self-checks, the status converges to degraded.
	//
	// example:
	//
	// online
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the gym. This parameter is immutable after creation. The current valid value is local_gym.
	//
	// example:
	//
	// local_gym
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The time when the resource was last updated in ISO 8601 format.
	//
	// example:
	//
	// 2026-11-30T08:45:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s Gym) String() string {
	return dara.Prettify(s)
}

func (s Gym) GoString() string {
	return s.String()
}

func (s *Gym) GetActions() []*GymAction {
	return s.Actions
}

func (s *Gym) GetAssets() *GymAssets {
	return s.Assets
}

func (s *Gym) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *Gym) GetCreateTime() *string {
	return s.CreateTime
}

func (s *Gym) GetDescription() *string {
	return s.Description
}

func (s *Gym) GetDesiredState() *string {
	return s.DesiredState
}

func (s *Gym) GetDisplayName() *string {
	return s.DisplayName
}

func (s *Gym) GetGymId() *string {
	return s.GymId
}

func (s *Gym) GetHealthCode() *string {
	return s.HealthCode
}

func (s *Gym) GetLastSeenAt() *string {
	return s.LastSeenAt
}

func (s *Gym) GetMaxConcurrency() *int64 {
	return s.MaxConcurrency
}

func (s *Gym) GetOccupancy() *string {
	return s.Occupancy
}

func (s *Gym) GetOccupiedBy() *string {
	return s.OccupiedBy
}

func (s *Gym) GetRuntimeInfo() map[string]interface{} {
	return s.RuntimeInfo
}

func (s *Gym) GetStatus() *string {
	return s.Status
}

func (s *Gym) GetType() *string {
	return s.Type
}

func (s *Gym) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *Gym) SetActions(v []*GymAction) *Gym {
	s.Actions = v
	return s
}

func (s *Gym) SetAssets(v *GymAssets) *Gym {
	s.Assets = v
	return s
}

func (s *Gym) SetConfig(v map[string]interface{}) *Gym {
	s.Config = v
	return s
}

func (s *Gym) SetCreateTime(v string) *Gym {
	s.CreateTime = &v
	return s
}

func (s *Gym) SetDescription(v string) *Gym {
	s.Description = &v
	return s
}

func (s *Gym) SetDesiredState(v string) *Gym {
	s.DesiredState = &v
	return s
}

func (s *Gym) SetDisplayName(v string) *Gym {
	s.DisplayName = &v
	return s
}

func (s *Gym) SetGymId(v string) *Gym {
	s.GymId = &v
	return s
}

func (s *Gym) SetHealthCode(v string) *Gym {
	s.HealthCode = &v
	return s
}

func (s *Gym) SetLastSeenAt(v string) *Gym {
	s.LastSeenAt = &v
	return s
}

func (s *Gym) SetMaxConcurrency(v int64) *Gym {
	s.MaxConcurrency = &v
	return s
}

func (s *Gym) SetOccupancy(v string) *Gym {
	s.Occupancy = &v
	return s
}

func (s *Gym) SetOccupiedBy(v string) *Gym {
	s.OccupiedBy = &v
	return s
}

func (s *Gym) SetRuntimeInfo(v map[string]interface{}) *Gym {
	s.RuntimeInfo = v
	return s
}

func (s *Gym) SetStatus(v string) *Gym {
	s.Status = &v
	return s
}

func (s *Gym) SetType(v string) *Gym {
	s.Type = &v
	return s
}

func (s *Gym) SetUpdateTime(v string) *Gym {
	s.UpdateTime = &v
	return s
}

func (s *Gym) Validate() error {
	if s.Actions != nil {
		for _, item := range s.Actions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Assets != nil {
		if err := s.Assets.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GymAssets struct {
	// The prompt snapshot entries.
	//
	// example:
	//
	// [{"assetId":"prompt-system","name":"system.md","targetId":"prompts/system.md","content":"请回答用户的问题。"}]
	Prompts []*GymAsset `json:"prompts,omitempty" xml:"prompts,omitempty" type:"Repeated"`
	// The skill snapshot entries.
	//
	// example:
	//
	// [{"name":"support","targetId":"skills/support/SKILL.md","version":"1.0.0"}]
	Skills []*GymAsset `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// Specifies whether the snapshot or returned asset content is truncated.
	//
	// example:
	//
	// false
	Truncated *bool `json:"truncated,omitempty" xml:"truncated,omitempty"`
}

func (s GymAssets) String() string {
	return dara.Prettify(s)
}

func (s GymAssets) GoString() string {
	return s.String()
}

func (s *GymAssets) GetPrompts() []*GymAsset {
	return s.Prompts
}

func (s *GymAssets) GetSkills() []*GymAsset {
	return s.Skills
}

func (s *GymAssets) GetTruncated() *bool {
	return s.Truncated
}

func (s *GymAssets) SetPrompts(v []*GymAsset) *GymAssets {
	s.Prompts = v
	return s
}

func (s *GymAssets) SetSkills(v []*GymAsset) *GymAssets {
	s.Skills = v
	return s
}

func (s *GymAssets) SetTruncated(v bool) *GymAssets {
	s.Truncated = &v
	return s
}

func (s *GymAssets) Validate() error {
	if s.Prompts != nil {
		for _, item := range s.Prompts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Skills != nil {
		for _, item := range s.Skills {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
