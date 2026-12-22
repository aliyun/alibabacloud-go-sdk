// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunAgentTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizRegionId(v string) *RunAgentTaskRequest
	GetBizRegionId() *string
	SetInstanceIds(v []*string) *RunAgentTaskRequest
	GetInstanceIds() []*string
	SetMaxSteps(v int32) *RunAgentTaskRequest
	GetMaxSteps() *int32
	SetRunConfig(v *RunAgentTaskRequestRunConfig) *RunAgentTaskRequest
	GetRunConfig() *RunAgentTaskRequestRunConfig
	SetSaveArtifacts(v bool) *RunAgentTaskRequest
	GetSaveArtifacts() *bool
	SetScheduleId(v string) *RunAgentTaskRequest
	GetScheduleId() *string
	SetTargets(v []*RunAgentTaskRequestTargets) *RunAgentTaskRequest
	GetTargets() []*RunAgentTaskRequestTargets
	SetTaskConfigId(v string) *RunAgentTaskRequest
	GetTaskConfigId() *string
	SetTimeoutSeconds(v int32) *RunAgentTaskRequest
	GetTimeoutSeconds() *int32
	SetUserPrompt(v string) *RunAgentTaskRequest
	GetUserPrompt() *string
}

type RunAgentTaskRequest struct {
	// The region ID of the mobile node.
	//
	// example:
	//
	// cn-shanghai
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// The list of mobile node IDs. A single request supports up to 100 nodes.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The maximum number of execution steps for the task to prevent infinite loops. Valid values: 50 to 1000. Default value: 50.
	//
	// example:
	//
	// 50
	MaxSteps *int32 `json:"MaxSteps,omitempty" xml:"MaxSteps,omitempty"`
	// The runtime configuration that contains the runtime parameters for the current task, such as skills.
	//
	// example:
	//
	// {"Skills":["sk-abc","sk-def"]}
	RunConfig *RunAgentTaskRequestRunConfig `json:"RunConfig,omitempty" xml:"RunConfig,omitempty" type:"Struct"`
	// Specifies whether to write the task artifacts to the user\"s OSS.
	//
	// example:
	//
	// true
	SaveArtifacts *bool `json:"SaveArtifacts,omitempty" xml:"SaveArtifacts,omitempty"`
	// The scheduling plan ID. If specified, the execution record is associated with the corresponding scheduled task to facilitate aggregation by scheduling dimension.
	//
	// example:
	//
	// sch-260625-pbj2****
	ScheduleId *string `json:"ScheduleId,omitempty" xml:"ScheduleId,omitempty"`
	// The target array. Each element is an object that contains InstanceId and SessionId.
	Targets []*RunAgentTaskRequestTargets `json:"Targets,omitempty" xml:"Targets,omitempty" type:"Repeated"`
	// The task configuration ID. This ID is used to trigger a task with the specified configuration.
	//
	// example:
	//
	// tsk-260625-49be****
	TaskConfigId *string `json:"TaskConfigId,omitempty" xml:"TaskConfigId,omitempty"`
	// The task timeout period in seconds. Valid values: 300 to 3600. Default value: 3600.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"TimeoutSeconds,omitempty" xml:"TimeoutSeconds,omitempty"`
	// The user prompt in natural language. The agent performs operations based on this prompt.
	//
	// example:
	//
	// Download DingTalk from the app store
	UserPrompt *string `json:"UserPrompt,omitempty" xml:"UserPrompt,omitempty"`
}

func (s RunAgentTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s RunAgentTaskRequest) GoString() string {
	return s.String()
}

func (s *RunAgentTaskRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *RunAgentTaskRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *RunAgentTaskRequest) GetMaxSteps() *int32 {
	return s.MaxSteps
}

func (s *RunAgentTaskRequest) GetRunConfig() *RunAgentTaskRequestRunConfig {
	return s.RunConfig
}

func (s *RunAgentTaskRequest) GetSaveArtifacts() *bool {
	return s.SaveArtifacts
}

func (s *RunAgentTaskRequest) GetScheduleId() *string {
	return s.ScheduleId
}

func (s *RunAgentTaskRequest) GetTargets() []*RunAgentTaskRequestTargets {
	return s.Targets
}

func (s *RunAgentTaskRequest) GetTaskConfigId() *string {
	return s.TaskConfigId
}

func (s *RunAgentTaskRequest) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *RunAgentTaskRequest) GetUserPrompt() *string {
	return s.UserPrompt
}

func (s *RunAgentTaskRequest) SetBizRegionId(v string) *RunAgentTaskRequest {
	s.BizRegionId = &v
	return s
}

func (s *RunAgentTaskRequest) SetInstanceIds(v []*string) *RunAgentTaskRequest {
	s.InstanceIds = v
	return s
}

func (s *RunAgentTaskRequest) SetMaxSteps(v int32) *RunAgentTaskRequest {
	s.MaxSteps = &v
	return s
}

func (s *RunAgentTaskRequest) SetRunConfig(v *RunAgentTaskRequestRunConfig) *RunAgentTaskRequest {
	s.RunConfig = v
	return s
}

func (s *RunAgentTaskRequest) SetSaveArtifacts(v bool) *RunAgentTaskRequest {
	s.SaveArtifacts = &v
	return s
}

func (s *RunAgentTaskRequest) SetScheduleId(v string) *RunAgentTaskRequest {
	s.ScheduleId = &v
	return s
}

func (s *RunAgentTaskRequest) SetTargets(v []*RunAgentTaskRequestTargets) *RunAgentTaskRequest {
	s.Targets = v
	return s
}

func (s *RunAgentTaskRequest) SetTaskConfigId(v string) *RunAgentTaskRequest {
	s.TaskConfigId = &v
	return s
}

func (s *RunAgentTaskRequest) SetTimeoutSeconds(v int32) *RunAgentTaskRequest {
	s.TimeoutSeconds = &v
	return s
}

func (s *RunAgentTaskRequest) SetUserPrompt(v string) *RunAgentTaskRequest {
	s.UserPrompt = &v
	return s
}

func (s *RunAgentTaskRequest) Validate() error {
	if s.RunConfig != nil {
		if err := s.RunConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type RunAgentTaskRequestRunConfig struct {
	// The custom agent ID. This parameter specifies the agent that executes the current task. If you do not specify this parameter, the agent parsed from the session or task configuration is used.
	//
	// example:
	//
	// agt-0hbe4n5gm9uc*****
	AgentId *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The artifact destination. This parameter is optional. If this parameter is not specified, the existing semantics of SaveArtifacts are used, and artifacts are saved to the default instance directory of the bound workspace bucket. When Type is set to OSSFS_MOUNT, it is a canary release feature and is currently available only to user accounts. If a non-user account specifies this type, the request is synchronously rejected before the task is created, and the UnsupportedOssfsArtifactTarget error code is returned. CLOUD_PHONE_LOCAL is not subject to this restriction. Only version 2612W1 is supported.
	//
	// example:
	//
	// {"Type":"OSSFS_MOUNT","Uri":"/mnt/qwen/output/"}
	Artifact *RunAgentTaskRequestRunConfigArtifact `json:"Artifact,omitempty" xml:"Artifact,omitempty" type:"Struct"`
	// The list of task attachments. The SourceType of all attachments within the same task must be consistent, with a maximum of 5 attachments. By default, 15 file types are allowed: videos (mp4, mov, mkv, avi), images (jpg, jpeg, png), and plain text (txt, md, html, json, csv, xml, yaml, log), and the whitelist can be extended online. The size of a single file is validated by the frontend (videos and images ≤ 100 MB, plain text ≤ 500 MB). Authorization is borne by the address itself, and no AccessToken is required. Only version 2612W1 is supported.
	//
	// example:
	//
	// [{"SourceType":"OSS","Uri":"https://bucket.oss-cn-hangzhou.aliyuncs.com/uid/task-input/req/a.png?Expires=..&Signature=..","Name":"a.png"}]
	InputFiles []*RunAgentTaskRequestRunConfigInputFiles `json:"InputFiles,omitempty" xml:"InputFiles,omitempty" type:"Repeated"`
	// The model code. This parameter specifies the model used for the current task. If you do not specify this parameter, the model bound to the agent is used.
	//
	// example:
	//
	// qwen3.7-plus
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The list of skill IDs. You can specify up to 10 skill IDs. Only the first skill ID is passed through when the command is issued. All skill IDs are stored in the task_skill_relation table for reverse lookup.
	//
	// example:
	//
	// ["sk-abc","sk-def"]
	Skills []*string `json:"Skills,omitempty" xml:"Skills,omitempty" type:"Repeated"`
}

func (s RunAgentTaskRequestRunConfig) String() string {
	return dara.Prettify(s)
}

func (s RunAgentTaskRequestRunConfig) GoString() string {
	return s.String()
}

func (s *RunAgentTaskRequestRunConfig) GetAgentId() *string {
	return s.AgentId
}

func (s *RunAgentTaskRequestRunConfig) GetArtifact() *RunAgentTaskRequestRunConfigArtifact {
	return s.Artifact
}

func (s *RunAgentTaskRequestRunConfig) GetInputFiles() []*RunAgentTaskRequestRunConfigInputFiles {
	return s.InputFiles
}

func (s *RunAgentTaskRequestRunConfig) GetModelId() *string {
	return s.ModelId
}

func (s *RunAgentTaskRequestRunConfig) GetSkills() []*string {
	return s.Skills
}

func (s *RunAgentTaskRequestRunConfig) SetAgentId(v string) *RunAgentTaskRequestRunConfig {
	s.AgentId = &v
	return s
}

func (s *RunAgentTaskRequestRunConfig) SetArtifact(v *RunAgentTaskRequestRunConfigArtifact) *RunAgentTaskRequestRunConfig {
	s.Artifact = v
	return s
}

func (s *RunAgentTaskRequestRunConfig) SetInputFiles(v []*RunAgentTaskRequestRunConfigInputFiles) *RunAgentTaskRequestRunConfig {
	s.InputFiles = v
	return s
}

func (s *RunAgentTaskRequestRunConfig) SetModelId(v string) *RunAgentTaskRequestRunConfig {
	s.ModelId = &v
	return s
}

func (s *RunAgentTaskRequestRunConfig) SetSkills(v []*string) *RunAgentTaskRequestRunConfig {
	s.Skills = v
	return s
}

func (s *RunAgentTaskRequestRunConfig) Validate() error {
	if s.Artifact != nil {
		if err := s.Artifact.Validate(); err != nil {
			return err
		}
	}
	if s.InputFiles != nil {
		for _, item := range s.InputFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type RunAgentTaskRequestRunConfigArtifact struct {
	// The artifact destination type: OSS, CLOUD_PHONE_LOCAL, or OSSFS_MOUNT. If this parameter is omitted, only OSS is identified by the Uri prefix, and the device path must be explicitly declared. OSSFS_MOUNT is currently rolled out as a canary release feature based on the account whitelist. If a non-whitelisted account specifies this type, the request is synchronously rejected before the task is created, and the UnsupportedOssfsArtifactTarget error code is returned. CLOUD_PHONE_LOCAL is not subject to the whitelist restriction.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The artifact target directory. When Type is set to OSS, the value is in the oss://bucket/prefix/ format and must be the same as the bound workspace storage. Custom artifact buckets are not supported in the current phase. When Type is set to a local or mounted path, the value is the absolute directory on the device.
	//
	// example:
	//
	// oss://bucket/tasks/task-1/
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s RunAgentTaskRequestRunConfigArtifact) String() string {
	return dara.Prettify(s)
}

func (s RunAgentTaskRequestRunConfigArtifact) GoString() string {
	return s.String()
}

func (s *RunAgentTaskRequestRunConfigArtifact) GetType() *string {
	return s.Type
}

func (s *RunAgentTaskRequestRunConfigArtifact) GetUri() *string {
	return s.Uri
}

func (s *RunAgentTaskRequestRunConfigArtifact) SetType(v string) *RunAgentTaskRequestRunConfigArtifact {
	s.Type = &v
	return s
}

func (s *RunAgentTaskRequestRunConfigArtifact) SetUri(v string) *RunAgentTaskRequestRunConfigArtifact {
	s.Uri = &v
	return s
}

func (s *RunAgentTaskRequestRunConfigArtifact) Validate() error {
	return dara.Validate(s)
}

type RunAgentTaskRequestRunConfigInputFiles struct {
	// The attachment source type: OSS, CLOUD_PHONE_LOCAL, or OSSFS_MOUNT. The attachment source does not verify the account whitelist. The path visibility of OSSFS_MOUNT is determined by the client-side runtime.
	//
	// example:
	//
	// OSS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The attachment address. When SourceType is set to OSS, this is an HTTPS presigned download URL that supports the GET method. When SourceType is set to CLOUD_PHONE_LOCAL or OSSFS_MOUNT, this is the absolute path on the device.
	//
	// example:
	//
	// https://bucket.oss-cn-hangzhou.aliyuncs.com/uid/task-input/req/a.png?Expires=..&Signature=..
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s RunAgentTaskRequestRunConfigInputFiles) String() string {
	return dara.Prettify(s)
}

func (s RunAgentTaskRequestRunConfigInputFiles) GoString() string {
	return s.String()
}

func (s *RunAgentTaskRequestRunConfigInputFiles) GetSourceType() *string {
	return s.SourceType
}

func (s *RunAgentTaskRequestRunConfigInputFiles) GetUri() *string {
	return s.Uri
}

func (s *RunAgentTaskRequestRunConfigInputFiles) SetSourceType(v string) *RunAgentTaskRequestRunConfigInputFiles {
	s.SourceType = &v
	return s
}

func (s *RunAgentTaskRequestRunConfigInputFiles) SetUri(v string) *RunAgentTaskRequestRunConfigInputFiles {
	s.Uri = &v
	return s
}

func (s *RunAgentTaskRequestRunConfigInputFiles) Validate() error {
	return dara.Validate(s)
}

type RunAgentTaskRequestTargets struct {
	// The mobile node ID, such as acp-xxx.
	//
	// example:
	//
	// acp-5hh4a31emkt6u****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The session ID. Tasks with the same session ID share the context, such as ses-260702-21b****.
	//
	// example:
	//
	// ses-260702-21bh****。
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s RunAgentTaskRequestTargets) String() string {
	return dara.Prettify(s)
}

func (s RunAgentTaskRequestTargets) GoString() string {
	return s.String()
}

func (s *RunAgentTaskRequestTargets) GetInstanceId() *string {
	return s.InstanceId
}

func (s *RunAgentTaskRequestTargets) GetSessionId() *string {
	return s.SessionId
}

func (s *RunAgentTaskRequestTargets) SetInstanceId(v string) *RunAgentTaskRequestTargets {
	s.InstanceId = &v
	return s
}

func (s *RunAgentTaskRequestTargets) SetSessionId(v string) *RunAgentTaskRequestTargets {
	s.SessionId = &v
	return s
}

func (s *RunAgentTaskRequestTargets) Validate() error {
	return dara.Validate(s)
}
