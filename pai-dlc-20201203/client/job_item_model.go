// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iJobItem interface {
	dara.Model
	String() string
	GoString() string
	SetAccessibility(v string) *JobItem
	GetAccessibility() *string
	SetClusterId(v string) *JobItem
	GetClusterId() *string
	SetCodeSource(v *JobItemCodeSource) *JobItem
	GetCodeSource() *JobItemCodeSource
	SetCredentialConfig(v *CredentialConfig) *JobItem
	GetCredentialConfig() *CredentialConfig
	SetDataSources(v []*JobItemDataSources) *JobItem
	GetDataSources() []*JobItemDataSources
	SetDisplayName(v string) *JobItem
	GetDisplayName() *string
	SetDuration(v int64) *JobItem
	GetDuration() *int64
	SetElasticSpec(v *JobElasticSpec) *JobItem
	GetElasticSpec() *JobElasticSpec
	SetEnablePreemptibleJob(v bool) *JobItem
	GetEnablePreemptibleJob() *bool
	SetEnabledDebugger(v bool) *JobItem
	GetEnabledDebugger() *bool
	SetEnvs(v map[string]*string) *JobItem
	GetEnvs() map[string]*string
	SetGmtCreateTime(v string) *JobItem
	GetGmtCreateTime() *string
	SetGmtFailedTime(v string) *JobItem
	GetGmtFailedTime() *string
	SetGmtFinishTime(v string) *JobItem
	GetGmtFinishTime() *string
	SetGmtModifiedTime(v string) *JobItem
	GetGmtModifiedTime() *string
	SetGmtRunningTime(v string) *JobItem
	GetGmtRunningTime() *string
	SetGmtStoppedTime(v string) *JobItem
	GetGmtStoppedTime() *string
	SetGmtSubmittedTime(v string) *JobItem
	GetGmtSubmittedTime() *string
	SetGmtSuccessedTime(v string) *JobItem
	GetGmtSuccessedTime() *string
	SetIsDeleted(v bool) *JobItem
	GetIsDeleted() *bool
	SetJobId(v string) *JobItem
	GetJobId() *string
	SetJobMaxRunningTimeMinutes(v int64) *JobItem
	GetJobMaxRunningTimeMinutes() *int64
	SetJobReplicaStatuses(v []*JobReplicaStatus) *JobItem
	GetJobReplicaStatuses() []*JobReplicaStatus
	SetJobSpecs(v []*JobSpec) *JobItem
	GetJobSpecs() []*JobSpec
	SetJobType(v string) *JobItem
	GetJobType() *string
	SetNodeCount(v string) *JobItem
	GetNodeCount() *string
	SetNodeNames(v []*string) *JobItem
	GetNodeNames() []*string
	SetPods(v []*PodItem) *JobItem
	GetPods() []*PodItem
	SetPriority(v int32) *JobItem
	GetPriority() *int32
	SetReasonCode(v string) *JobItem
	GetReasonCode() *string
	SetReasonMessage(v string) *JobItem
	GetReasonMessage() *string
	SetRequestCPU(v int64) *JobItem
	GetRequestCPU() *int64
	SetRequestGPU(v string) *JobItem
	GetRequestGPU() *string
	SetRequestMemory(v string) *JobItem
	GetRequestMemory() *string
	SetResourceId(v string) *JobItem
	GetResourceId() *string
	SetResourceLevel(v string) *JobItem
	GetResourceLevel() *string
	SetResourceName(v string) *JobItem
	GetResourceName() *string
	SetResourceQuotaName(v string) *JobItem
	GetResourceQuotaName() *string
	SetResourceType(v string) *JobItem
	GetResourceType() *string
	SetRestartTimes(v string) *JobItem
	GetRestartTimes() *string
	SetRetryCount(v int32) *JobItem
	GetRetryCount() *int32
	SetRunningDuration(v float64) *JobItem
	GetRunningDuration() *float64
	SetSchedulingStrategy(v string) *JobItem
	GetSchedulingStrategy() *string
	SetSettings(v *JobSettings) *JobItem
	GetSettings() *JobSettings
	SetStatus(v string) *JobItem
	GetStatus() *string
	SetStatusHistory(v []*StatusTransitionItem) *JobItem
	GetStatusHistory() []*StatusTransitionItem
	SetSubStatus(v string) *JobItem
	GetSubStatus() *string
	SetSuccessPolicy(v string) *JobItem
	GetSuccessPolicy() *string
	SetSystemEnvs(v map[string]*string) *JobItem
	GetSystemEnvs() map[string]*string
	SetTemplateId(v string) *JobItem
	GetTemplateId() *string
	SetTemplateName(v string) *JobItem
	GetTemplateName() *string
	SetTenantId(v string) *JobItem
	GetTenantId() *string
	SetThirdpartyLibDir(v string) *JobItem
	GetThirdpartyLibDir() *string
	SetThirdpartyLibs(v []*string) *JobItem
	GetThirdpartyLibs() []*string
	SetUseOversoldResource(v bool) *JobItem
	GetUseOversoldResource() *bool
	SetUserCommand(v string) *JobItem
	GetUserCommand() *string
	SetUserId(v string) *JobItem
	GetUserId() *string
	SetUserScript(v string) *JobItem
	GetUserScript() *string
	SetUserVpc(v *JobItemUserVpc) *JobItem
	GetUserVpc() *JobItemUserVpc
	SetUsername(v string) *JobItem
	GetUsername() *string
	SetWorkingDir(v string) *JobItem
	GetWorkingDir() *string
	SetWorkspaceId(v string) *JobItem
	GetWorkspaceId() *string
	SetWorkspaceName(v string) *JobItem
	GetWorkspaceName() *string
	SetSupportedProfilingTypes(v string) *JobItem
	GetSupportedProfilingTypes() *string
}

type JobItem struct {
	// The visibility.
	//
	// example:
	//
	// PUBLIC
	Accessibility *string `json:"Accessibility,omitempty" xml:"Accessibility,omitempty"`
	// The cluster ID.
	//
	// example:
	//
	// ****1316721349****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The code source configuration used by the job.
	CodeSource *JobItemCodeSource `json:"CodeSource,omitempty" xml:"CodeSource,omitempty" type:"Struct"`
	// The access credential configuration associated with the job.
	CredentialConfig *CredentialConfig `json:"CredentialConfig,omitempty" xml:"CredentialConfig,omitempty"`
	// The list of all datasource configs used by the job.
	DataSources []*JobItemDataSources `json:"DataSources,omitempty" xml:"DataSources,omitempty" type:"Repeated"`
	// The job name.
	//
	// example:
	//
	// tf-mnist-test
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The runtime of the job, in seconds.
	//
	// example:
	//
	// 243
	Duration *int64 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The elastic job parameters.
	ElasticSpec *JobElasticSpec `json:"ElasticSpec,omitempty" xml:"ElasticSpec,omitempty"`
	// Specifies whether the preemptible job feature is enabled.
	//
	// example:
	//
	// false
	EnablePreemptibleJob *bool `json:"EnablePreemptibleJob,omitempty" xml:"EnablePreemptibleJob,omitempty"`
	// Specifies whether debugger analysis is enabled.
	//
	// example:
	//
	// false
	EnabledDebugger *bool `json:"EnabledDebugger,omitempty" xml:"EnabledDebugger,omitempty"`
	// The environment variables injected during job execution.
	//
	// example:
	//
	// {"ENABLE_DEBUG_MODE":"true"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// The time when the job was created, in UTC.
	//
	// example:
	//
	// 2025-04-16T07:25:34Z
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The time when the job failed (UTC).
	//
	// example:
	//
	// null
	GmtFailedTime *string `json:"GmtFailedTime,omitempty" xml:"GmtFailedTime,omitempty"`
	// The time when the job was completed (UTC).
	//
	// example:
	//
	// 2025-04-16T07:28:20Z
	GmtFinishTime *string `json:"GmtFinishTime,omitempty" xml:"GmtFinishTime,omitempty"`
	// The time when the job was modified (UTC).
	//
	// example:
	//
	// 2025-04-16T07:28:22Z
	GmtModifiedTime *string `json:"GmtModifiedTime,omitempty" xml:"GmtModifiedTime,omitempty"`
	// The time when the job started running, in UTC.
	//
	// example:
	//
	// 2025-04-16T07:26:41Z
	GmtRunningTime *string `json:"GmtRunningTime,omitempty" xml:"GmtRunningTime,omitempty"`
	// The time when the job was stopped (UTC).
	//
	// example:
	//
	// null
	GmtStoppedTime *string `json:"GmtStoppedTime,omitempty" xml:"GmtStoppedTime,omitempty"`
	// The time when the job was submitted, in UTC.
	//
	// example:
	//
	// 2025-04-16T07:26:14Z
	GmtSubmittedTime *string `json:"GmtSubmittedTime,omitempty" xml:"GmtSubmittedTime,omitempty"`
	// The time when the job was successfully completed, in UTC.
	//
	// example:
	//
	// 2025-04-16T07:28:20Z
	GmtSuccessedTime *string `json:"GmtSuccessedTime,omitempty" xml:"GmtSuccessedTime,omitempty"`
	// Indicates whether the job is deleted.
	//
	// example:
	//
	// false
	IsDeleted *bool `json:"IsDeleted,omitempty" xml:"IsDeleted,omitempty"`
	// The job ID.
	//
	// example:
	//
	// dlc-20210126170216-********
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The maximum runtime of the job.
	//
	// example:
	//
	// 0
	JobMaxRunningTimeMinutes *int64 `json:"JobMaxRunningTimeMinutes,omitempty" xml:"JobMaxRunningTimeMinutes,omitempty"`
	// The list of replica running statuses for each job role.
	JobReplicaStatuses []*JobReplicaStatus `json:"JobReplicaStatuses,omitempty" xml:"JobReplicaStatuses,omitempty" type:"Repeated"`
	// The node configurations during job execution.
	JobSpecs []*JobSpec `json:"JobSpecs,omitempty" xml:"JobSpecs,omitempty" type:"Repeated"`
	// The job type. Valid values:
	//
	// - TFJob
	//
	// - PyTorchJob
	//
	// - MPIJob
	//
	// - XGBoostJob
	//
	// - OneFlowJob
	//
	// - ElasticBatchJob
	//
	// - RayJob
	//
	// - SlurmJob
	//
	// example:
	//
	// TFJob
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 1
	NodeCount *string `json:"NodeCount,omitempty" xml:"NodeCount,omitempty"`
	// The node names.
	NodeNames []*string `json:"NodeNames,omitempty" xml:"NodeNames,omitempty" type:"Repeated"`
	// The pods.
	Pods []*PodItem `json:"Pods,omitempty" xml:"Pods,omitempty" type:"Repeated"`
	// The priority of the job.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The reason code for the current status of the job. Valid values:
	//
	// - InvalidParameter
	//
	// - JobSucceeded
	//
	// - JobStoppedByUser
	//
	// example:
	//
	// JobStoppedByUser
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The detailed description of the reason for the current status of the job.
	//
	// example:
	//
	// Job is stopped by user.
	ReasonMessage *string `json:"ReasonMessage,omitempty" xml:"ReasonMessage,omitempty"`
	// The requested CPU resources.
	//
	// example:
	//
	// 1
	RequestCPU *int64 `json:"RequestCPU,omitempty" xml:"RequestCPU,omitempty"`
	// The requested GPU resources.
	//
	// example:
	//
	// 1
	RequestGPU *string `json:"RequestGPU,omitempty" xml:"RequestGPU,omitempty"`
	// The requested memory resources.
	//
	// example:
	//
	// 1Gi
	RequestMemory *string `json:"RequestMemory,omitempty" xml:"RequestMemory,omitempty"`
	// The ID of the resource group where the job runs.
	//
	// example:
	//
	// dlc-quota
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource level during job execution.
	//
	// example:
	//
	// L0
	ResourceLevel *string `json:"ResourceLevel,omitempty" xml:"ResourceLevel,omitempty"`
	// The name of the resource on which the job runs.
	//
	// example:
	//
	// my_resource_group
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// The name of the resource quota.
	//
	// example:
	//
	// test
	ResourceQuotaName *string `json:"ResourceQuotaName,omitempty" xml:"ResourceQuotaName,omitempty"`
	// The type of the resource. Valid values include ECS, Lingjun, and ACS.
	//
	// example:
	//
	// ECS
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The number of times the job is restarted.
	//
	// example:
	//
	// 1
	RestartTimes *string `json:"RestartTimes,omitempty" xml:"RestartTimes,omitempty"`
	// The configured number of retries for the job.
	//
	// example:
	//
	// 0
	RetryCount *int32 `json:"RetryCount,omitempty" xml:"RetryCount,omitempty"`
	// The cumulative running and scaling duration of the job based on its status history, in seconds. The value can contain decimals. Queuing and environment preparation time are not included. A value of 0 indicates that the cumulative duration is zero. A value of -1 indicates that the duration cannot be calculated or the calculation is disabled.
	//
	// example:
	//
	// 473.5
	RunningDuration *float64 `json:"RunningDuration,omitempty" xml:"RunningDuration,omitempty"`
	// The scheduling strategy of the job.
	//
	// example:
	//
	// Auto
	SchedulingStrategy *string `json:"SchedulingStrategy,omitempty" xml:"SchedulingStrategy,omitempty"`
	// The additional parameters of the job.
	Settings *JobSettings `json:"Settings,omitempty" xml:"Settings,omitempty"`
	// The job status. Valid values:
	//
	// - Succeeded
	//
	// - Failed
	//
	// example:
	//
	// Stopped
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The status transition information of the job.
	StatusHistory []*StatusTransitionItem `json:"StatusHistory,omitempty" xml:"StatusHistory,omitempty" type:"Repeated"`
	// The substatus of the job, such as the preemption retry status.
	//
	// example:
	//
	// Restarting
	SubStatus *string `json:"SubStatus,omitempty" xml:"SubStatus,omitempty"`
	// The success policy of the job.
	//
	// example:
	//
	// AllWorkers
	SuccessPolicy *string `json:"SuccessPolicy,omitempty" xml:"SuccessPolicy,omitempty"`
	// The system environment variable configurations.
	//
	// example:
	//
	// {"ENABLE_DEBUG_MODE":"true"}
	SystemEnvs map[string]*string `json:"SystemEnvs,omitempty" xml:"SystemEnvs,omitempty"`
	// The ID of the job template used to create the job.
	//
	// example:
	//
	// tplmceolmf2****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The name of the job template used to create the job.
	//
	// example:
	//
	// job-template-example-1778047****
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// ****93955616****
	TenantId *string `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The directory where the requirements.txt file for third-party libraries is located.
	//
	// example:
	//
	// /root/code/
	ThirdpartyLibDir *string `json:"ThirdpartyLibDir,omitempty" xml:"ThirdpartyLibDir,omitempty"`
	// The list of third-party Python libraries installed before the job runs.
	ThirdpartyLibs []*string `json:"ThirdpartyLibs,omitempty" xml:"ThirdpartyLibs,omitempty" type:"Repeated"`
	// Specifies whether the job uses oversold resources.
	//
	// example:
	//
	// false
	UseOversoldResource *bool `json:"UseOversoldResource,omitempty" xml:"UseOversoldResource,omitempty"`
	// The startup command run on each node of the job.
	//
	// example:
	//
	// python /root/code/mnist.py
	UserCommand *string `json:"UserCommand,omitempty" xml:"UserCommand,omitempty"`
	// The UID of the user to whom the job belongs.
	//
	// example:
	//
	// 123456789
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The user script.
	//
	// example:
	//
	// ls
	UserScript *string `json:"UserScript,omitempty" xml:"UserScript,omitempty"`
	// The user VPC.
	//
	// example:
	//
	// {"VpcId":"vpc-2zed***","SwitchId":"vsw-2ze6***","SecurityGroupId":"sg-2zeef***","DefaultRoute":"eth0"}
	UserVpc *JobItemUserVpc `json:"UserVpc,omitempty" xml:"UserVpc,omitempty" type:"Struct"`
	// The username of the user who submitted the job.
	//
	// example:
	//
	// pai-dlc-role
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
	// The working directory.
	//
	// example:
	//
	// /mnt/data
	WorkingDir *string `json:"WorkingDir,omitempty" xml:"WorkingDir,omitempty"`
	// The ID of the workspace to which the job belongs.
	//
	// example:
	//
	// 268
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
	// The name of the workspace to which the job belongs.
	//
	// example:
	//
	// dlc-workspace
	WorkspaceName *string `json:"WorkspaceName,omitempty" xml:"WorkspaceName,omitempty"`
	// Deprecated
	//
	// The list of supported profiling types, separated by commas, such as sysom. An empty string indicates that profiling is not supported.
	//
	// example:
	//
	// sysom
	SupportedProfilingTypes *string `json:"supportedProfilingTypes,omitempty" xml:"supportedProfilingTypes,omitempty"`
}

func (s JobItem) String() string {
	return dara.Prettify(s)
}

func (s JobItem) GoString() string {
	return s.String()
}

func (s *JobItem) GetAccessibility() *string {
	return s.Accessibility
}

func (s *JobItem) GetClusterId() *string {
	return s.ClusterId
}

func (s *JobItem) GetCodeSource() *JobItemCodeSource {
	return s.CodeSource
}

func (s *JobItem) GetCredentialConfig() *CredentialConfig {
	return s.CredentialConfig
}

func (s *JobItem) GetDataSources() []*JobItemDataSources {
	return s.DataSources
}

func (s *JobItem) GetDisplayName() *string {
	return s.DisplayName
}

func (s *JobItem) GetDuration() *int64 {
	return s.Duration
}

func (s *JobItem) GetElasticSpec() *JobElasticSpec {
	return s.ElasticSpec
}

func (s *JobItem) GetEnablePreemptibleJob() *bool {
	return s.EnablePreemptibleJob
}

func (s *JobItem) GetEnabledDebugger() *bool {
	return s.EnabledDebugger
}

func (s *JobItem) GetEnvs() map[string]*string {
	return s.Envs
}

func (s *JobItem) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *JobItem) GetGmtFailedTime() *string {
	return s.GmtFailedTime
}

func (s *JobItem) GetGmtFinishTime() *string {
	return s.GmtFinishTime
}

func (s *JobItem) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *JobItem) GetGmtRunningTime() *string {
	return s.GmtRunningTime
}

func (s *JobItem) GetGmtStoppedTime() *string {
	return s.GmtStoppedTime
}

func (s *JobItem) GetGmtSubmittedTime() *string {
	return s.GmtSubmittedTime
}

func (s *JobItem) GetGmtSuccessedTime() *string {
	return s.GmtSuccessedTime
}

func (s *JobItem) GetIsDeleted() *bool {
	return s.IsDeleted
}

func (s *JobItem) GetJobId() *string {
	return s.JobId
}

func (s *JobItem) GetJobMaxRunningTimeMinutes() *int64 {
	return s.JobMaxRunningTimeMinutes
}

func (s *JobItem) GetJobReplicaStatuses() []*JobReplicaStatus {
	return s.JobReplicaStatuses
}

func (s *JobItem) GetJobSpecs() []*JobSpec {
	return s.JobSpecs
}

func (s *JobItem) GetJobType() *string {
	return s.JobType
}

func (s *JobItem) GetNodeCount() *string {
	return s.NodeCount
}

func (s *JobItem) GetNodeNames() []*string {
	return s.NodeNames
}

func (s *JobItem) GetPods() []*PodItem {
	return s.Pods
}

func (s *JobItem) GetPriority() *int32 {
	return s.Priority
}

func (s *JobItem) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *JobItem) GetReasonMessage() *string {
	return s.ReasonMessage
}

func (s *JobItem) GetRequestCPU() *int64 {
	return s.RequestCPU
}

func (s *JobItem) GetRequestGPU() *string {
	return s.RequestGPU
}

func (s *JobItem) GetRequestMemory() *string {
	return s.RequestMemory
}

func (s *JobItem) GetResourceId() *string {
	return s.ResourceId
}

func (s *JobItem) GetResourceLevel() *string {
	return s.ResourceLevel
}

func (s *JobItem) GetResourceName() *string {
	return s.ResourceName
}

func (s *JobItem) GetResourceQuotaName() *string {
	return s.ResourceQuotaName
}

func (s *JobItem) GetResourceType() *string {
	return s.ResourceType
}

func (s *JobItem) GetRestartTimes() *string {
	return s.RestartTimes
}

func (s *JobItem) GetRetryCount() *int32 {
	return s.RetryCount
}

func (s *JobItem) GetRunningDuration() *float64 {
	return s.RunningDuration
}

func (s *JobItem) GetSchedulingStrategy() *string {
	return s.SchedulingStrategy
}

func (s *JobItem) GetSettings() *JobSettings {
	return s.Settings
}

func (s *JobItem) GetStatus() *string {
	return s.Status
}

func (s *JobItem) GetStatusHistory() []*StatusTransitionItem {
	return s.StatusHistory
}

func (s *JobItem) GetSubStatus() *string {
	return s.SubStatus
}

func (s *JobItem) GetSuccessPolicy() *string {
	return s.SuccessPolicy
}

func (s *JobItem) GetSystemEnvs() map[string]*string {
	return s.SystemEnvs
}

func (s *JobItem) GetTemplateId() *string {
	return s.TemplateId
}

func (s *JobItem) GetTemplateName() *string {
	return s.TemplateName
}

func (s *JobItem) GetTenantId() *string {
	return s.TenantId
}

func (s *JobItem) GetThirdpartyLibDir() *string {
	return s.ThirdpartyLibDir
}

func (s *JobItem) GetThirdpartyLibs() []*string {
	return s.ThirdpartyLibs
}

func (s *JobItem) GetUseOversoldResource() *bool {
	return s.UseOversoldResource
}

func (s *JobItem) GetUserCommand() *string {
	return s.UserCommand
}

func (s *JobItem) GetUserId() *string {
	return s.UserId
}

func (s *JobItem) GetUserScript() *string {
	return s.UserScript
}

func (s *JobItem) GetUserVpc() *JobItemUserVpc {
	return s.UserVpc
}

func (s *JobItem) GetUsername() *string {
	return s.Username
}

func (s *JobItem) GetWorkingDir() *string {
	return s.WorkingDir
}

func (s *JobItem) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *JobItem) GetWorkspaceName() *string {
	return s.WorkspaceName
}

func (s *JobItem) GetSupportedProfilingTypes() *string {
	return s.SupportedProfilingTypes
}

func (s *JobItem) SetAccessibility(v string) *JobItem {
	s.Accessibility = &v
	return s
}

func (s *JobItem) SetClusterId(v string) *JobItem {
	s.ClusterId = &v
	return s
}

func (s *JobItem) SetCodeSource(v *JobItemCodeSource) *JobItem {
	s.CodeSource = v
	return s
}

func (s *JobItem) SetCredentialConfig(v *CredentialConfig) *JobItem {
	s.CredentialConfig = v
	return s
}

func (s *JobItem) SetDataSources(v []*JobItemDataSources) *JobItem {
	s.DataSources = v
	return s
}

func (s *JobItem) SetDisplayName(v string) *JobItem {
	s.DisplayName = &v
	return s
}

func (s *JobItem) SetDuration(v int64) *JobItem {
	s.Duration = &v
	return s
}

func (s *JobItem) SetElasticSpec(v *JobElasticSpec) *JobItem {
	s.ElasticSpec = v
	return s
}

func (s *JobItem) SetEnablePreemptibleJob(v bool) *JobItem {
	s.EnablePreemptibleJob = &v
	return s
}

func (s *JobItem) SetEnabledDebugger(v bool) *JobItem {
	s.EnabledDebugger = &v
	return s
}

func (s *JobItem) SetEnvs(v map[string]*string) *JobItem {
	s.Envs = v
	return s
}

func (s *JobItem) SetGmtCreateTime(v string) *JobItem {
	s.GmtCreateTime = &v
	return s
}

func (s *JobItem) SetGmtFailedTime(v string) *JobItem {
	s.GmtFailedTime = &v
	return s
}

func (s *JobItem) SetGmtFinishTime(v string) *JobItem {
	s.GmtFinishTime = &v
	return s
}

func (s *JobItem) SetGmtModifiedTime(v string) *JobItem {
	s.GmtModifiedTime = &v
	return s
}

func (s *JobItem) SetGmtRunningTime(v string) *JobItem {
	s.GmtRunningTime = &v
	return s
}

func (s *JobItem) SetGmtStoppedTime(v string) *JobItem {
	s.GmtStoppedTime = &v
	return s
}

func (s *JobItem) SetGmtSubmittedTime(v string) *JobItem {
	s.GmtSubmittedTime = &v
	return s
}

func (s *JobItem) SetGmtSuccessedTime(v string) *JobItem {
	s.GmtSuccessedTime = &v
	return s
}

func (s *JobItem) SetIsDeleted(v bool) *JobItem {
	s.IsDeleted = &v
	return s
}

func (s *JobItem) SetJobId(v string) *JobItem {
	s.JobId = &v
	return s
}

func (s *JobItem) SetJobMaxRunningTimeMinutes(v int64) *JobItem {
	s.JobMaxRunningTimeMinutes = &v
	return s
}

func (s *JobItem) SetJobReplicaStatuses(v []*JobReplicaStatus) *JobItem {
	s.JobReplicaStatuses = v
	return s
}

func (s *JobItem) SetJobSpecs(v []*JobSpec) *JobItem {
	s.JobSpecs = v
	return s
}

func (s *JobItem) SetJobType(v string) *JobItem {
	s.JobType = &v
	return s
}

func (s *JobItem) SetNodeCount(v string) *JobItem {
	s.NodeCount = &v
	return s
}

func (s *JobItem) SetNodeNames(v []*string) *JobItem {
	s.NodeNames = v
	return s
}

func (s *JobItem) SetPods(v []*PodItem) *JobItem {
	s.Pods = v
	return s
}

func (s *JobItem) SetPriority(v int32) *JobItem {
	s.Priority = &v
	return s
}

func (s *JobItem) SetReasonCode(v string) *JobItem {
	s.ReasonCode = &v
	return s
}

func (s *JobItem) SetReasonMessage(v string) *JobItem {
	s.ReasonMessage = &v
	return s
}

func (s *JobItem) SetRequestCPU(v int64) *JobItem {
	s.RequestCPU = &v
	return s
}

func (s *JobItem) SetRequestGPU(v string) *JobItem {
	s.RequestGPU = &v
	return s
}

func (s *JobItem) SetRequestMemory(v string) *JobItem {
	s.RequestMemory = &v
	return s
}

func (s *JobItem) SetResourceId(v string) *JobItem {
	s.ResourceId = &v
	return s
}

func (s *JobItem) SetResourceLevel(v string) *JobItem {
	s.ResourceLevel = &v
	return s
}

func (s *JobItem) SetResourceName(v string) *JobItem {
	s.ResourceName = &v
	return s
}

func (s *JobItem) SetResourceQuotaName(v string) *JobItem {
	s.ResourceQuotaName = &v
	return s
}

func (s *JobItem) SetResourceType(v string) *JobItem {
	s.ResourceType = &v
	return s
}

func (s *JobItem) SetRestartTimes(v string) *JobItem {
	s.RestartTimes = &v
	return s
}

func (s *JobItem) SetRetryCount(v int32) *JobItem {
	s.RetryCount = &v
	return s
}

func (s *JobItem) SetRunningDuration(v float64) *JobItem {
	s.RunningDuration = &v
	return s
}

func (s *JobItem) SetSchedulingStrategy(v string) *JobItem {
	s.SchedulingStrategy = &v
	return s
}

func (s *JobItem) SetSettings(v *JobSettings) *JobItem {
	s.Settings = v
	return s
}

func (s *JobItem) SetStatus(v string) *JobItem {
	s.Status = &v
	return s
}

func (s *JobItem) SetStatusHistory(v []*StatusTransitionItem) *JobItem {
	s.StatusHistory = v
	return s
}

func (s *JobItem) SetSubStatus(v string) *JobItem {
	s.SubStatus = &v
	return s
}

func (s *JobItem) SetSuccessPolicy(v string) *JobItem {
	s.SuccessPolicy = &v
	return s
}

func (s *JobItem) SetSystemEnvs(v map[string]*string) *JobItem {
	s.SystemEnvs = v
	return s
}

func (s *JobItem) SetTemplateId(v string) *JobItem {
	s.TemplateId = &v
	return s
}

func (s *JobItem) SetTemplateName(v string) *JobItem {
	s.TemplateName = &v
	return s
}

func (s *JobItem) SetTenantId(v string) *JobItem {
	s.TenantId = &v
	return s
}

func (s *JobItem) SetThirdpartyLibDir(v string) *JobItem {
	s.ThirdpartyLibDir = &v
	return s
}

func (s *JobItem) SetThirdpartyLibs(v []*string) *JobItem {
	s.ThirdpartyLibs = v
	return s
}

func (s *JobItem) SetUseOversoldResource(v bool) *JobItem {
	s.UseOversoldResource = &v
	return s
}

func (s *JobItem) SetUserCommand(v string) *JobItem {
	s.UserCommand = &v
	return s
}

func (s *JobItem) SetUserId(v string) *JobItem {
	s.UserId = &v
	return s
}

func (s *JobItem) SetUserScript(v string) *JobItem {
	s.UserScript = &v
	return s
}

func (s *JobItem) SetUserVpc(v *JobItemUserVpc) *JobItem {
	s.UserVpc = v
	return s
}

func (s *JobItem) SetUsername(v string) *JobItem {
	s.Username = &v
	return s
}

func (s *JobItem) SetWorkingDir(v string) *JobItem {
	s.WorkingDir = &v
	return s
}

func (s *JobItem) SetWorkspaceId(v string) *JobItem {
	s.WorkspaceId = &v
	return s
}

func (s *JobItem) SetWorkspaceName(v string) *JobItem {
	s.WorkspaceName = &v
	return s
}

func (s *JobItem) SetSupportedProfilingTypes(v string) *JobItem {
	s.SupportedProfilingTypes = &v
	return s
}

func (s *JobItem) Validate() error {
	if s.CodeSource != nil {
		if err := s.CodeSource.Validate(); err != nil {
			return err
		}
	}
	if s.CredentialConfig != nil {
		if err := s.CredentialConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DataSources != nil {
		for _, item := range s.DataSources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ElasticSpec != nil {
		if err := s.ElasticSpec.Validate(); err != nil {
			return err
		}
	}
	if s.JobReplicaStatuses != nil {
		for _, item := range s.JobReplicaStatuses {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.JobSpecs != nil {
		for _, item := range s.JobSpecs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Pods != nil {
		for _, item := range s.Pods {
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
	if s.StatusHistory != nil {
		for _, item := range s.StatusHistory {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UserVpc != nil {
		if err := s.UserVpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type JobItemCodeSource struct {
	// The branch of the code repository.
	//
	// example:
	//
	// master
	Branch *string `json:"Branch,omitempty" xml:"Branch,omitempty"`
	// The ID of the code source configuration.
	//
	// example:
	//
	// code-20210111103721-********
	CodeSourceId *string `json:"CodeSourceId,omitempty" xml:"CodeSourceId,omitempty"`
	// The commit ID of the code repository used by the job.
	//
	// example:
	//
	// 44da109b59f8596152987eaa8f3b2487bb******
	Commit *string `json:"Commit,omitempty" xml:"Commit,omitempty"`
	// The local mount path of the code.
	//
	// example:
	//
	// /mnt/data
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
}

func (s JobItemCodeSource) String() string {
	return dara.Prettify(s)
}

func (s JobItemCodeSource) GoString() string {
	return s.String()
}

func (s *JobItemCodeSource) GetBranch() *string {
	return s.Branch
}

func (s *JobItemCodeSource) GetCodeSourceId() *string {
	return s.CodeSourceId
}

func (s *JobItemCodeSource) GetCommit() *string {
	return s.Commit
}

func (s *JobItemCodeSource) GetMountPath() *string {
	return s.MountPath
}

func (s *JobItemCodeSource) SetBranch(v string) *JobItemCodeSource {
	s.Branch = &v
	return s
}

func (s *JobItemCodeSource) SetCodeSourceId(v string) *JobItemCodeSource {
	s.CodeSourceId = &v
	return s
}

func (s *JobItemCodeSource) SetCommit(v string) *JobItemCodeSource {
	s.Commit = &v
	return s
}

func (s *JobItemCodeSource) SetMountPath(v string) *JobItemCodeSource {
	s.MountPath = &v
	return s
}

func (s *JobItemCodeSource) Validate() error {
	return dara.Validate(s)
}

type JobItemDataSources struct {
	// The ID of the datasource config.
	//
	// example:
	//
	// data-20210114104214-********
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The local mount path of the data source.
	//
	// example:
	//
	// /mnt/data
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
}

func (s JobItemDataSources) String() string {
	return dara.Prettify(s)
}

func (s JobItemDataSources) GoString() string {
	return s.String()
}

func (s *JobItemDataSources) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *JobItemDataSources) GetMountPath() *string {
	return s.MountPath
}

func (s *JobItemDataSources) SetDataSourceId(v string) *JobItemDataSources {
	s.DataSourceId = &v
	return s
}

func (s *JobItemDataSources) SetMountPath(v string) *JobItemDataSources {
	s.MountPath = &v
	return s
}

func (s *JobItemDataSources) Validate() error {
	return dara.Validate(s)
}

type JobItemUserVpc struct {
	// The default routing. Valid values:
	//
	// - eth0: Uses the default network interface controller (NIC) to access external networks through the public gateway.
	//
	// - eth1: Uses user elastic network interfaces (ENIs) to access external networks through the private gateway.
	//
	// example:
	//
	// eth0
	DefaultRoute *string `json:"DefaultRoute,omitempty" xml:"DefaultRoute,omitempty"`
	// The extended CIDR blocks to connect.
	ExtendedCidrs []*string `json:"ExtendedCidrs,omitempty" xml:"ExtendedCidrs,omitempty" type:"Repeated"`
	// The security group ID.
	//
	// example:
	//
	// sg-2zeef***
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-2ze6***
	SwitchId *string `json:"SwitchId,omitempty" xml:"SwitchId,omitempty"`
	// VPC ID
	//
	// example:
	//
	// vpc-2zed***
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s JobItemUserVpc) String() string {
	return dara.Prettify(s)
}

func (s JobItemUserVpc) GoString() string {
	return s.String()
}

func (s *JobItemUserVpc) GetDefaultRoute() *string {
	return s.DefaultRoute
}

func (s *JobItemUserVpc) GetExtendedCidrs() []*string {
	return s.ExtendedCidrs
}

func (s *JobItemUserVpc) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *JobItemUserVpc) GetSwitchId() *string {
	return s.SwitchId
}

func (s *JobItemUserVpc) GetVpcId() *string {
	return s.VpcId
}

func (s *JobItemUserVpc) SetDefaultRoute(v string) *JobItemUserVpc {
	s.DefaultRoute = &v
	return s
}

func (s *JobItemUserVpc) SetExtendedCidrs(v []*string) *JobItemUserVpc {
	s.ExtendedCidrs = v
	return s
}

func (s *JobItemUserVpc) SetSecurityGroupId(v string) *JobItemUserVpc {
	s.SecurityGroupId = &v
	return s
}

func (s *JobItemUserVpc) SetSwitchId(v string) *JobItemUserVpc {
	s.SwitchId = &v
	return s
}

func (s *JobItemUserVpc) SetVpcId(v string) *JobItemUserVpc {
	s.VpcId = &v
	return s
}

func (s *JobItemUserVpc) Validate() error {
	return dara.Validate(s)
}
