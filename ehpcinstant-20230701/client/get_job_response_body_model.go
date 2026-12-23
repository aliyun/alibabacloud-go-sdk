// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobInfo(v *GetJobResponseBodyJobInfo) *GetJobResponseBody
	GetJobInfo() *GetJobResponseBodyJobInfo
	SetRequestId(v string) *GetJobResponseBody
	GetRequestId() *string
}

type GetJobResponseBody struct {
	// The job details.
	JobInfo *GetJobResponseBodyJobInfo `json:"JobInfo,omitempty" xml:"JobInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobResponseBody) GetJobInfo() *GetJobResponseBodyJobInfo {
	return s.JobInfo
}

func (s *GetJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobResponseBody) SetJobInfo(v *GetJobResponseBodyJobInfo) *GetJobResponseBody {
	s.JobInfo = v
	return s
}

func (s *GetJobResponseBody) SetRequestId(v string) *GetJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobResponseBody) Validate() error {
	if s.JobInfo != nil {
		if err := s.JobInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobResponseBodyJobInfo struct {
	// The additional information about the application.
	//
	// example:
	//
	// {\"xxx\": \"xxxxx\"}
	AppExtraInfo *string `json:"AppExtraInfo,omitempty" xml:"AppExtraInfo,omitempty"`
	// The time when the job was submitted. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-03-05 20:00:46
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The dependency policy.
	DependencyPolicy *GetJobResponseBodyJobInfoDependencyPolicy `json:"DependencyPolicy,omitempty" xml:"DependencyPolicy,omitempty" type:"Struct"`
	// The resource deployment policy.
	DeploymentPolicy *GetJobResponseBodyJobInfoDeploymentPolicy `json:"DeploymentPolicy,omitempty" xml:"DeploymentPolicy,omitempty" type:"Struct"`
	// The time when the job ended. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-03-05 20:01:48
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The job description.
	//
	// example:
	//
	// Demo
	JobDescription *string `json:"JobDescription,omitempty" xml:"JobDescription,omitempty"`
	// The job ID.
	//
	// example:
	//
	// job-xxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The job name.
	//
	// example:
	//
	// testJob
	JobName      *string `json:"JobName,omitempty" xml:"JobName,omitempty"`
	JobScheduler *string `json:"JobScheduler,omitempty" xml:"JobScheduler,omitempty"`
	// The security policy.
	SecurityPolicy *GetJobResponseBodyJobInfoSecurityPolicy `json:"SecurityPolicy,omitempty" xml:"SecurityPolicy,omitempty" type:"Struct"`
	// The time when the job started. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-03-05 20:00:48
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The job status. Valid values:
	//
	// - Pending: The job is queued.
	//
	// - Initing: The job is being initialized.
	//
	// - Succeed: The job completed successfully.
	//
	// - Failed: The job failed.
	//
	// - Running: The job is running.
	//
	// - Exception: A scheduling exception occurred.
	//
	// - Retrying: The job is being retried.
	//
	// - Expired: The job timed out.
	//
	// - Deleted: The job is deleted.
	//
	// - Suspended: The job is suspended.
	//
	// - Restarting: The job is being restarted.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of tasks. Currently, only one task is supported.
	Tasks []*GetJobResponseBodyJobInfoTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfo) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfo) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfo) GetAppExtraInfo() *string {
	return s.AppExtraInfo
}

func (s *GetJobResponseBodyJobInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetJobResponseBodyJobInfo) GetDependencyPolicy() *GetJobResponseBodyJobInfoDependencyPolicy {
	return s.DependencyPolicy
}

func (s *GetJobResponseBodyJobInfo) GetDeploymentPolicy() *GetJobResponseBodyJobInfoDeploymentPolicy {
	return s.DeploymentPolicy
}

func (s *GetJobResponseBodyJobInfo) GetEndTime() *string {
	return s.EndTime
}

func (s *GetJobResponseBodyJobInfo) GetJobDescription() *string {
	return s.JobDescription
}

func (s *GetJobResponseBodyJobInfo) GetJobId() *string {
	return s.JobId
}

func (s *GetJobResponseBodyJobInfo) GetJobName() *string {
	return s.JobName
}

func (s *GetJobResponseBodyJobInfo) GetJobScheduler() *string {
	return s.JobScheduler
}

func (s *GetJobResponseBodyJobInfo) GetSecurityPolicy() *GetJobResponseBodyJobInfoSecurityPolicy {
	return s.SecurityPolicy
}

func (s *GetJobResponseBodyJobInfo) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobResponseBodyJobInfo) GetStatus() *string {
	return s.Status
}

func (s *GetJobResponseBodyJobInfo) GetTasks() []*GetJobResponseBodyJobInfoTasks {
	return s.Tasks
}

func (s *GetJobResponseBodyJobInfo) SetAppExtraInfo(v string) *GetJobResponseBodyJobInfo {
	s.AppExtraInfo = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetCreateTime(v string) *GetJobResponseBodyJobInfo {
	s.CreateTime = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetDependencyPolicy(v *GetJobResponseBodyJobInfoDependencyPolicy) *GetJobResponseBodyJobInfo {
	s.DependencyPolicy = v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetDeploymentPolicy(v *GetJobResponseBodyJobInfoDeploymentPolicy) *GetJobResponseBodyJobInfo {
	s.DeploymentPolicy = v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetEndTime(v string) *GetJobResponseBodyJobInfo {
	s.EndTime = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetJobDescription(v string) *GetJobResponseBodyJobInfo {
	s.JobDescription = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetJobId(v string) *GetJobResponseBodyJobInfo {
	s.JobId = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetJobName(v string) *GetJobResponseBodyJobInfo {
	s.JobName = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetJobScheduler(v string) *GetJobResponseBodyJobInfo {
	s.JobScheduler = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetSecurityPolicy(v *GetJobResponseBodyJobInfoSecurityPolicy) *GetJobResponseBodyJobInfo {
	s.SecurityPolicy = v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetStartTime(v string) *GetJobResponseBodyJobInfo {
	s.StartTime = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetStatus(v string) *GetJobResponseBodyJobInfo {
	s.Status = &v
	return s
}

func (s *GetJobResponseBodyJobInfo) SetTasks(v []*GetJobResponseBodyJobInfoTasks) *GetJobResponseBodyJobInfo {
	s.Tasks = v
	return s
}

func (s *GetJobResponseBodyJobInfo) Validate() error {
	if s.DependencyPolicy != nil {
		if err := s.DependencyPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.DeploymentPolicy != nil {
		if err := s.DeploymentPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.SecurityPolicy != nil {
		if err := s.SecurityPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.Tasks != nil {
		for _, item := range s.Tasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoDependencyPolicy struct {
	// The job dependencies. A maximum of 10 dependencies are supported.
	JobDependency []*GetJobResponseBodyJobInfoDependencyPolicyJobDependency `json:"JobDependency,omitempty" xml:"JobDependency,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfoDependencyPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoDependencyPolicy) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoDependencyPolicy) GetJobDependency() []*GetJobResponseBodyJobInfoDependencyPolicyJobDependency {
	return s.JobDependency
}

func (s *GetJobResponseBodyJobInfoDependencyPolicy) SetJobDependency(v []*GetJobResponseBodyJobInfoDependencyPolicyJobDependency) *GetJobResponseBodyJobInfoDependencyPolicy {
	s.JobDependency = v
	return s
}

func (s *GetJobResponseBodyJobInfoDependencyPolicy) Validate() error {
	if s.JobDependency != nil {
		for _, item := range s.JobDependency {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoDependencyPolicyJobDependency struct {
	// The job ID.
	//
	// example:
	//
	// job-bjxxxxxxxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The dependency type. Valid values:
	//
	// - AfterSucceeded: All subtasks of the dependent job or array job run successfully (the exit code is 0).
	//
	// - AfterFailed: Any subtask of the dependent job or array job fails (the exit code is not 0).
	//
	// - AfterAny: The dependent job finishes running, regardless of success or failure.
	//
	// - AfterCorresponding: The corresponding subtask of the dependent array job runs successfully (the exit code is 0).
	//
	// Default value: AfterSucceeded.
	//
	// example:
	//
	// AfterSucceeded
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetJobResponseBodyJobInfoDependencyPolicyJobDependency) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoDependencyPolicyJobDependency) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoDependencyPolicyJobDependency) GetJobId() *string {
	return s.JobId
}

func (s *GetJobResponseBodyJobInfoDependencyPolicyJobDependency) GetType() *string {
	return s.Type
}

func (s *GetJobResponseBodyJobInfoDependencyPolicyJobDependency) SetJobId(v string) *GetJobResponseBodyJobInfoDependencyPolicyJobDependency {
	s.JobId = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDependencyPolicyJobDependency) SetType(v string) *GetJobResponseBodyJobInfoDependencyPolicyJobDependency {
	s.Type = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDependencyPolicyJobDependency) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoDeploymentPolicy struct {
	// The resource type. Currently, only Dedicated is supported. To use this value, you must apply to be added to the whitelist.
	//
	// example:
	//
	// Dedicated
	AllocationSpec *string `json:"AllocationSpec,omitempty" xml:"AllocationSpec,omitempty"`
	// The computing power level. Valid values:
	//
	// - General: general-purpose.
	//
	// - Performance: high-performance.
	//
	// Default value: General.
	//
	// example:
	//
	// General
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The network configuration information.
	Network *GetJobResponseBodyJobInfoDeploymentPolicyNetwork `json:"Network,omitempty" xml:"Network,omitempty" type:"Struct"`
	// The resource pool.
	//
	// example:
	//
	// testpool
	Pool *string `json:"Pool,omitempty" xml:"Pool,omitempty"`
	// The priority.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The list of job tags.
	Tags []*GetJobResponseBodyJobInfoDeploymentPolicyTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfoDeploymentPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoDeploymentPolicy) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) GetAllocationSpec() *string {
	return s.AllocationSpec
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) GetLevel() *string {
	return s.Level
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) GetNetwork() *GetJobResponseBodyJobInfoDeploymentPolicyNetwork {
	return s.Network
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) GetPool() *string {
	return s.Pool
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) GetPriority() *int32 {
	return s.Priority
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) GetTags() []*GetJobResponseBodyJobInfoDeploymentPolicyTags {
	return s.Tags
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) SetAllocationSpec(v string) *GetJobResponseBodyJobInfoDeploymentPolicy {
	s.AllocationSpec = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) SetLevel(v string) *GetJobResponseBodyJobInfoDeploymentPolicy {
	s.Level = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) SetNetwork(v *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) *GetJobResponseBodyJobInfoDeploymentPolicy {
	s.Network = v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) SetPool(v string) *GetJobResponseBodyJobInfoDeploymentPolicy {
	s.Pool = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) SetPriority(v int32) *GetJobResponseBodyJobInfoDeploymentPolicy {
	s.Priority = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) SetTags(v []*GetJobResponseBodyJobInfoDeploymentPolicyTags) *GetJobResponseBodyJobInfoDeploymentPolicy {
	s.Tags = v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicy) Validate() error {
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoDeploymentPolicyNetwork struct {
	// Specifies whether to create the resource in the zone corresponding to the passed vSwitch parameter. Valid values:
	//
	// - true: The resource is created in the zone corresponding to the passed vSwitch parameter.
	//
	// - false: The resource is created in any zone with available resources.
	//
	// example:
	//
	// false
	EnableENIMapping *bool `json:"EnableENIMapping,omitempty" xml:"EnableENIMapping,omitempty"`
	// Specifies whether to create a public IP address.
	//
	// example:
	//
	// false
	EnableExternalIpAddress *bool `json:"EnableExternalIpAddress,omitempty" xml:"EnableExternalIpAddress,omitempty"`
	// The VPC connection ID.
	//
	// example:
	//
	// vc-xxx
	VpcConnectionId *string `json:"VpcConnectionId,omitempty" xml:"VpcConnectionId,omitempty"`
	// The vSwitch array.
	Vswitch []*string `json:"Vswitch,omitempty" xml:"Vswitch,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfoDeploymentPolicyNetwork) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoDeploymentPolicyNetwork) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) GetEnableENIMapping() *bool {
	return s.EnableENIMapping
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) GetEnableExternalIpAddress() *bool {
	return s.EnableExternalIpAddress
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) GetVpcConnectionId() *string {
	return s.VpcConnectionId
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) GetVswitch() []*string {
	return s.Vswitch
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) SetEnableENIMapping(v bool) *GetJobResponseBodyJobInfoDeploymentPolicyNetwork {
	s.EnableENIMapping = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) SetEnableExternalIpAddress(v bool) *GetJobResponseBodyJobInfoDeploymentPolicyNetwork {
	s.EnableExternalIpAddress = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) SetVpcConnectionId(v string) *GetJobResponseBodyJobInfoDeploymentPolicyNetwork {
	s.VpcConnectionId = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) SetVswitch(v []*string) *GetJobResponseBodyJobInfoDeploymentPolicyNetwork {
	s.Vswitch = v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyNetwork) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoDeploymentPolicyTags struct {
	// The job tag key.
	//
	// example:
	//
	// TestKey
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The job tag value.
	//
	// example:
	//
	// TestValue
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
}

func (s GetJobResponseBodyJobInfoDeploymentPolicyTags) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoDeploymentPolicyTags) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyTags) GetTagKey() *string {
	return s.TagKey
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyTags) GetTagValue() *string {
	return s.TagValue
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyTags) SetTagKey(v string) *GetJobResponseBodyJobInfoDeploymentPolicyTags {
	s.TagKey = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyTags) SetTagValue(v string) *GetJobResponseBodyJobInfoDeploymentPolicyTags {
	s.TagValue = &v
	return s
}

func (s *GetJobResponseBodyJobInfoDeploymentPolicyTags) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoSecurityPolicy struct {
	// The firewall policy.
	FireWallPolicy *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy `json:"FireWallPolicy,omitempty" xml:"FireWallPolicy,omitempty" type:"Struct"`
	// The security group.
	SecurityGroup *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup `json:"SecurityGroup,omitempty" xml:"SecurityGroup,omitempty" type:"Struct"`
}

func (s GetJobResponseBodyJobInfoSecurityPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoSecurityPolicy) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoSecurityPolicy) GetFireWallPolicy() *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy {
	return s.FireWallPolicy
}

func (s *GetJobResponseBodyJobInfoSecurityPolicy) GetSecurityGroup() *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup {
	return s.SecurityGroup
}

func (s *GetJobResponseBodyJobInfoSecurityPolicy) SetFireWallPolicy(v *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy) *GetJobResponseBodyJobInfoSecurityPolicy {
	s.FireWallPolicy = v
	return s
}

func (s *GetJobResponseBodyJobInfoSecurityPolicy) SetSecurityGroup(v *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup) *GetJobResponseBodyJobInfoSecurityPolicy {
	s.SecurityGroup = v
	return s
}

func (s *GetJobResponseBodyJobInfoSecurityPolicy) Validate() error {
	if s.FireWallPolicy != nil {
		if err := s.FireWallPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.SecurityGroup != nil {
		if err := s.SecurityGroup.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy struct {
	// The firewall policy array.
	FirewallPolicyIds []*string `json:"FirewallPolicyIds,omitempty" xml:"FirewallPolicyIds,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy) GetFirewallPolicyIds() []*string {
	return s.FirewallPolicyIds
}

func (s *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy) SetFirewallPolicyIds(v []*string) *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy {
	s.FirewallPolicyIds = v
	return s
}

func (s *GetJobResponseBodyJobInfoSecurityPolicyFireWallPolicy) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoSecurityPolicySecurityGroup struct {
	// The security group ID array.
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfoSecurityPolicySecurityGroup) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoSecurityPolicySecurityGroup) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup) SetSecurityGroupIds(v []*string) *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup {
	s.SecurityGroupIds = v
	return s
}

func (s *GetJobResponseBodyJobInfoSecurityPolicySecurityGroup) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoTasks struct {
	// The task execution policy.
	ExecutorPolicy *GetJobResponseBodyJobInfoTasksExecutorPolicy `json:"ExecutorPolicy,omitempty" xml:"ExecutorPolicy,omitempty" type:"Struct"`
	// The task execution status.
	ExecutorStatus []*GetJobResponseBodyJobInfoTasksExecutorStatus `json:"ExecutorStatus,omitempty" xml:"ExecutorStatus,omitempty" type:"Repeated"`
	// The task name.
	//
	// example:
	//
	// task0
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The task specification details.
	TaskSpec *GetJobResponseBodyJobInfoTasksTaskSpec `json:"TaskSpec,omitempty" xml:"TaskSpec,omitempty" type:"Struct"`
	// Specifies whether the job is a long-running job.
	//
	// example:
	//
	// true
	TaskSustainable *bool `json:"TaskSustainable,omitempty" xml:"TaskSustainable,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasks) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasks) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasks) GetExecutorPolicy() *GetJobResponseBodyJobInfoTasksExecutorPolicy {
	return s.ExecutorPolicy
}

func (s *GetJobResponseBodyJobInfoTasks) GetExecutorStatus() []*GetJobResponseBodyJobInfoTasksExecutorStatus {
	return s.ExecutorStatus
}

func (s *GetJobResponseBodyJobInfoTasks) GetTaskName() *string {
	return s.TaskName
}

func (s *GetJobResponseBodyJobInfoTasks) GetTaskSpec() *GetJobResponseBodyJobInfoTasksTaskSpec {
	return s.TaskSpec
}

func (s *GetJobResponseBodyJobInfoTasks) GetTaskSustainable() *bool {
	return s.TaskSustainable
}

func (s *GetJobResponseBodyJobInfoTasks) SetExecutorPolicy(v *GetJobResponseBodyJobInfoTasksExecutorPolicy) *GetJobResponseBodyJobInfoTasks {
	s.ExecutorPolicy = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasks) SetExecutorStatus(v []*GetJobResponseBodyJobInfoTasksExecutorStatus) *GetJobResponseBodyJobInfoTasks {
	s.ExecutorStatus = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasks) SetTaskName(v string) *GetJobResponseBodyJobInfoTasks {
	s.TaskName = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasks) SetTaskSpec(v *GetJobResponseBodyJobInfoTasksTaskSpec) *GetJobResponseBodyJobInfoTasks {
	s.TaskSpec = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasks) SetTaskSustainable(v bool) *GetJobResponseBodyJobInfoTasks {
	s.TaskSustainable = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasks) Validate() error {
	if s.ExecutorPolicy != nil {
		if err := s.ExecutorPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.ExecutorStatus != nil {
		for _, item := range s.ExecutorStatus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TaskSpec != nil {
		if err := s.TaskSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoTasksExecutorPolicy struct {
	// The array job details.
	ArraySpec *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec `json:"ArraySpec,omitempty" xml:"ArraySpec,omitempty" type:"Struct"`
	// The maximum number of nodes for job execution.
	//
	// example:
	//
	// 10
	MaxCount *int32 `json:"MaxCount,omitempty" xml:"MaxCount,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksExecutorPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksExecutorPolicy) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicy) GetArraySpec() *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec {
	return s.ArraySpec
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicy) GetMaxCount() *int32 {
	return s.MaxCount
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicy) SetArraySpec(v *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) *GetJobResponseBodyJobInfoTasksExecutorPolicy {
	s.ArraySpec = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicy) SetMaxCount(v int32) *GetJobResponseBodyJobInfoTasksExecutorPolicy {
	s.MaxCount = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicy) Validate() error {
	if s.ArraySpec != nil {
		if err := s.ArraySpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec struct {
	// The end value of the array job index. Valid values: 0 to 4999. The value must be greater than or equal to IndexStart.
	//
	// example:
	//
	// 9
	IndexEnd *int32 `json:"IndexEnd,omitempty" xml:"IndexEnd,omitempty"`
	// The start value of the array job index. Valid values: 0 to 4999.
	//
	// example:
	//
	// 0
	IndexStart *int32 `json:"IndexStart,omitempty" xml:"IndexStart,omitempty"`
	// The step size of the array job index.
	//
	// > For example, if IndexStart is 1, IndexEnd is 5, and IndexStep is 2, the array job contains three subtasks with indexes 1, 3, and 5.
	//
	// example:
	//
	// 1
	IndexStep *int32 `json:"IndexStep,omitempty" xml:"IndexStep,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) GetIndexEnd() *int32 {
	return s.IndexEnd
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) GetIndexStart() *int32 {
	return s.IndexStart
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) GetIndexStep() *int32 {
	return s.IndexStep
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) SetIndexEnd(v int32) *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec {
	s.IndexEnd = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) SetIndexStart(v int32) *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec {
	s.IndexStart = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) SetIndexStep(v int32) *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec {
	s.IndexStep = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorPolicyArraySpec) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoTasksExecutorStatus struct {
	// The sub-job ID.
	//
	// example:
	//
	// 0
	ArrayId *int32 `json:"ArrayId,omitempty" xml:"ArrayId,omitempty"`
	// The time when the job was created. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-02-04 13:54:10
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The time when the job ended. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-02-04 13:54:10
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The time when the job started. The time is in the YYYY-MM-DD HH:mm:ss format.
	//
	// example:
	//
	// 2024-02-04 13:54:10
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The job status.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The description of the status reason.
	//
	// example:
	//
	// Creating executor
	StatusReason *string `json:"StatusReason,omitempty" xml:"StatusReason,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksExecutorStatus) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksExecutorStatus) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) GetArrayId() *int32 {
	return s.ArrayId
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) GetEndTime() *string {
	return s.EndTime
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) GetStatus() *string {
	return s.Status
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) GetStatusReason() *string {
	return s.StatusReason
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) SetArrayId(v int32) *GetJobResponseBodyJobInfoTasksExecutorStatus {
	s.ArrayId = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) SetCreateTime(v string) *GetJobResponseBodyJobInfoTasksExecutorStatus {
	s.CreateTime = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) SetEndTime(v string) *GetJobResponseBodyJobInfoTasksExecutorStatus {
	s.EndTime = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) SetStartTime(v string) *GetJobResponseBodyJobInfoTasksExecutorStatus {
	s.StartTime = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) SetStatus(v string) *GetJobResponseBodyJobInfoTasksExecutorStatus {
	s.Status = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) SetStatusReason(v string) *GetJobResponseBodyJobInfoTasksExecutorStatus {
	s.StatusReason = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksExecutorStatus) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoTasksTaskSpec struct {
	// The list of dataset IDs.
	DatasetIds []*string `json:"DatasetIds,omitempty" xml:"DatasetIds,omitempty" type:"Repeated"`
	// The resource information.
	Resource *GetJobResponseBodyJobInfoTasksTaskSpecResource `json:"Resource,omitempty" xml:"Resource,omitempty" type:"Struct"`
	// The task retry policy.
	RetryPolicy *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy `json:"RetryPolicy,omitempty" xml:"RetryPolicy,omitempty" type:"Struct"`
	// The task execution configuration.
	TaskExecutor []*GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor `json:"TaskExecutor,omitempty" xml:"TaskExecutor,omitempty" type:"Repeated"`
	// The list of data volumes mounted to the task. A maximum of 10 data volumes are supported.
	VolumeMount []*GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount `json:"VolumeMount,omitempty" xml:"VolumeMount,omitempty" type:"Repeated"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpec) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpec) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) GetDatasetIds() []*string {
	return s.DatasetIds
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) GetResource() *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	return s.Resource
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) GetRetryPolicy() *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy {
	return s.RetryPolicy
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) GetTaskExecutor() []*GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor {
	return s.TaskExecutor
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) GetVolumeMount() []*GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount {
	return s.VolumeMount
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) SetDatasetIds(v []*string) *GetJobResponseBodyJobInfoTasksTaskSpec {
	s.DatasetIds = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) SetResource(v *GetJobResponseBodyJobInfoTasksTaskSpecResource) *GetJobResponseBodyJobInfoTasksTaskSpec {
	s.Resource = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) SetRetryPolicy(v *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) *GetJobResponseBodyJobInfoTasksTaskSpec {
	s.RetryPolicy = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) SetTaskExecutor(v []*GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor) *GetJobResponseBodyJobInfoTasksTaskSpec {
	s.TaskExecutor = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) SetVolumeMount(v []*GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) *GetJobResponseBodyJobInfoTasksTaskSpec {
	s.VolumeMount = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpec) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	if s.RetryPolicy != nil {
		if err := s.RetryPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.TaskExecutor != nil {
		for _, item := range s.TaskExecutor {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.VolumeMount != nil {
		for _, item := range s.VolumeMount {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoTasksTaskSpecResource struct {
	// The number of CPUs used to run the job.
	//
	// example:
	//
	// 1
	Cores *float32 `json:"Cores,omitempty" xml:"Cores,omitempty"`
	// The cloud disk array.
	Disks []*GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks `json:"Disks,omitempty" xml:"Disks,omitempty" type:"Repeated"`
	// Specifies whether to enable hyper-threading in the runtime environment. Default value: true.
	//
	// example:
	//
	// true
	EnableHT *bool `json:"EnableHT,omitempty" xml:"EnableHT,omitempty"`
	// The hostname prefix of the runtime environment. The following limits apply:
	//
	// - Periods (.) and hyphens (-) cannot be used as the first or last character, and cannot be used consecutively.
	//
	// - Windows environment: The length cannot exceed 10 characters. Periods (.) are not supported, and the name cannot contain only digits. It can contain uppercase and lowercase letters, digits, and hyphens (-).
	//
	// - Linux environment: The length cannot exceed 32 characters. Multiple periods (.) are supported. The string between two periods is a segment, and each segment can contain uppercase and lowercase letters, digits, and hyphens (-).
	//
	// example:
	//
	// compute
	HostNamePrefix *string `json:"HostNamePrefix,omitempty" xml:"HostNamePrefix,omitempty"`
	// The instance types of the runtime environment. A maximum of five instance types are supported.
	InstanceTypes []*string `json:"InstanceTypes,omitempty" xml:"InstanceTypes,omitempty" type:"Repeated"`
	// The total amount of memory resources. Unit: GiB.
	//
	// example:
	//
	// 4
	Memory *int32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecResource) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecResource) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) GetCores() *float32 {
	return s.Cores
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) GetDisks() []*GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks {
	return s.Disks
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) GetEnableHT() *bool {
	return s.EnableHT
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) GetHostNamePrefix() *string {
	return s.HostNamePrefix
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) GetInstanceTypes() []*string {
	return s.InstanceTypes
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) GetMemory() *int32 {
	return s.Memory
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) SetCores(v float32) *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	s.Cores = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) SetDisks(v []*GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	s.Disks = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) SetEnableHT(v bool) *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	s.EnableHT = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) SetHostNamePrefix(v string) *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	s.HostNamePrefix = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) SetInstanceTypes(v []*string) *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	s.InstanceTypes = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) SetMemory(v int32) *GetJobResponseBodyJobInfoTasksTaskSpecResource {
	s.Memory = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResource) Validate() error {
	if s.Disks != nil {
		for _, item := range s.Disks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks struct {
	// The size of the cloud disk.
	//
	// example:
	//
	// 100
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The cloud disk type. Valid values:
	//
	// - System: system cloud disk.
	//
	// - Data: data cloud disk.
	//
	// example:
	//
	// System
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) GetSize() *int32 {
	return s.Size
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) GetType() *string {
	return s.Type
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) SetSize(v int32) *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks {
	s.Size = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) SetType(v string) *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks {
	s.Type = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecResourceDisks) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy struct {
	// The retry rules. A maximum of 10 rules are supported.
	ExitCodeActions []*GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions `json:"ExitCodeActions,omitempty" xml:"ExitCodeActions,omitempty" type:"Repeated"`
	// The number of retries. Valid values: 1 to 10. Default value: 3.
	//
	// example:
	//
	// 3
	RetryCount *int32 `json:"RetryCount,omitempty" xml:"RetryCount,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) GetExitCodeActions() []*GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions {
	return s.ExitCodeActions
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) GetRetryCount() *int32 {
	return s.RetryCount
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) SetExitCodeActions(v []*GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy {
	s.ExitCodeActions = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) SetRetryCount(v int32) *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy {
	s.RetryCount = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicy) Validate() error {
	if s.ExitCodeActions != nil {
		for _, item := range s.ExitCodeActions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions struct {
	// The next action of the task. Valid values:
	//
	// - Retry: The job starts a new retry when a specific exit code is matched.
	//
	// - Exit: The job exits when a specific exit code is matched.
	//
	// example:
	//
	// Exit
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// The task exit code, which is used together with Action to form a job retry rule. Valid values: 0 to 255.
	//
	// example:
	//
	// 1
	ExitCode *int64 `json:"ExitCode,omitempty" xml:"ExitCode,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) GetAction() *string {
	return s.Action
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) GetExitCode() *int64 {
	return s.ExitCode
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) SetAction(v string) *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions {
	s.Action = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) SetExitCode(v int64) *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions {
	s.ExitCode = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecRetryPolicyExitCodeActions) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor struct {
	// The ECS instance.
	VM *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM `json:"VM,omitempty" xml:"VM,omitempty" type:"Struct"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor) GetVM() *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM {
	return s.VM
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor) SetVM(v *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor {
	s.VM = v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutor) Validate() error {
	if s.VM != nil {
		if err := s.VM.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM struct {
	// The image ID.
	//
	// example:
	//
	// m-xxxx
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The pre-processing script. The script must be Base64-encoded.
	//
	// example:
	//
	// ZWNobyAiMTIzNCIgPiBgZGF0ZSArJXNg
	PrologScript *string `json:"PrologScript,omitempty" xml:"PrologScript,omitempty"`
	// The job execution script. The script must be Base64-encoded.
	//
	// example:
	//
	// ZWNobyAiMTIzNCIgPiBgZGF0ZSArJXNg
	Script *string `json:"Script,omitempty" xml:"Script,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) GetImage() *string {
	return s.Image
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) GetPrologScript() *string {
	return s.PrologScript
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) GetScript() *string {
	return s.Script
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) SetImage(v string) *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM {
	s.Image = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) SetPrologScript(v string) *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM {
	s.PrologScript = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) SetScript(v string) *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM {
	s.Script = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecTaskExecutorVM) Validate() error {
	return dara.Validate(s)
}

type GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount struct {
	// The list of mount parameters for the data volume. The parameters are in key-value pair format and passed in JSON.
	//
	// - Sample format for mounting a NAS file system: {"server":"xxxxx-xxxxx.cn-heyuan.nas.aliyuncs.com","vers":"3","path":"/data","options":"nolock,tcp,noresvport"}
	//
	// > server indicates the mount target address of the NAS file system. path indicates the subdirectory under the NAS path, which must start with a forward slash (/) and already exist. vers indicates the NFS protocol version used to mount the NAS file system. We recommend that you use v3. options indicates the custom parameters used when mounting the NAS file system, in the format of "xxx,xxx,xxx".
	//
	// - Sample format for mounting an OSS bucket: {"bucket":"xxxxx", "url":"oss-cn-heyuan-internal.aliyuncs.com","path":"/data","akId":"xxxxx","akSecret":"xxxxx"}
	//
	// > bucket indicates the name of the OSS bucket. url indicates the endpoint of the OSS bucket. You can log on to the OSS console and obtain the endpoint on the Overview page of the bucket. path indicates the directory structure relative to the root directory of the bucket when mounting. The default value is /, and the directory must already exist. akId indicates the AccessKey ID used for direct authorization. akSecret indicates the AccessKey secret used for direct authorization.
	//
	// example:
	//
	// {"bucket":"demo-bucket","otherOpts":"-o allow_other","url":"oss-cn-hangzhou.aliyuncs.com"}
	MountOptions *string `json:"MountOptions,omitempty" xml:"MountOptions,omitempty"`
	// The directory where the data volume is mounted.
	//
	// > The content in the mount directory is directly overwritten by the content of the volume. Use this parameter with caution.
	//
	// example:
	//
	// /cromwell_inputs/1234abcd
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// The supported data volume types. Valid values:
	//
	// - alicloud/nas: mounts a NAS file system.
	//
	// - alicloud/oss: mounts an OSS bucket.
	//
	// example:
	//
	// alicloud/nas
	VolumeDriver *string `json:"VolumeDriver,omitempty" xml:"VolumeDriver,omitempty"`
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) String() string {
	return dara.Prettify(s)
}

func (s GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) GoString() string {
	return s.String()
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) GetMountOptions() *string {
	return s.MountOptions
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) GetMountPath() *string {
	return s.MountPath
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) GetVolumeDriver() *string {
	return s.VolumeDriver
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) SetMountOptions(v string) *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount {
	s.MountOptions = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) SetMountPath(v string) *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount {
	s.MountPath = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) SetVolumeDriver(v string) *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount {
	s.VolumeDriver = &v
	return s
}

func (s *GetJobResponseBodyJobInfoTasksTaskSpecVolumeMount) Validate() error {
	return dara.Validate(s)
}
