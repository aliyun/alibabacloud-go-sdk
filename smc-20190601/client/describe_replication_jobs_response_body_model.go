// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeReplicationJobsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeReplicationJobsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeReplicationJobsResponseBody
	GetPageSize() *int32
	SetReplicationJobs(v *DescribeReplicationJobsResponseBodyReplicationJobs) *DescribeReplicationJobsResponseBody
	GetReplicationJobs() *DescribeReplicationJobsResponseBodyReplicationJobs
	SetRequestId(v string) *DescribeReplicationJobsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeReplicationJobsResponseBody
	GetTotalCount() *int32
}

type DescribeReplicationJobsResponseBody struct {
	// The page number of the migration task list.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize        *int32                                              `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ReplicationJobs *DescribeReplicationJobsResponseBodyReplicationJobs `json:"ReplicationJobs,omitempty" xml:"ReplicationJobs,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 6E1187E8-843A-4850-B97E-2F17F00D48F7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of migration jobs.
	//
	// example:
	//
	// 5
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeReplicationJobsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeReplicationJobsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeReplicationJobsResponseBody) GetReplicationJobs() *DescribeReplicationJobsResponseBodyReplicationJobs {
	return s.ReplicationJobs
}

func (s *DescribeReplicationJobsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeReplicationJobsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeReplicationJobsResponseBody) SetPageNumber(v int32) *DescribeReplicationJobsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeReplicationJobsResponseBody) SetPageSize(v int32) *DescribeReplicationJobsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeReplicationJobsResponseBody) SetReplicationJobs(v *DescribeReplicationJobsResponseBodyReplicationJobs) *DescribeReplicationJobsResponseBody {
	s.ReplicationJobs = v
	return s
}

func (s *DescribeReplicationJobsResponseBody) SetRequestId(v string) *DescribeReplicationJobsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBody) SetTotalCount(v int32) *DescribeReplicationJobsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeReplicationJobsResponseBody) Validate() error {
	if s.ReplicationJobs != nil {
		if err := s.ReplicationJobs.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobs struct {
	ReplicationJob []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob `json:"ReplicationJob,omitempty" xml:"ReplicationJob,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobs) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobs) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobs) GetReplicationJob() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	return s.ReplicationJob
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobs) SetReplicationJob(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) *DescribeReplicationJobsResponseBodyReplicationJobs {
	s.ReplicationJob = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobs) Validate() error {
	if s.ReplicationJob != nil {
		for _, item := range s.ReplicationJob {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob struct {
	BusinessStatus         *string                                                                               `json:"BusinessStatus,omitempty" xml:"BusinessStatus,omitempty"`
	ContainerNamespace     *string                                                                               `json:"ContainerNamespace,omitempty" xml:"ContainerNamespace,omitempty"`
	ContainerRepository    *string                                                                               `json:"ContainerRepository,omitempty" xml:"ContainerRepository,omitempty"`
	ContainerTag           *string                                                                               `json:"ContainerTag,omitempty" xml:"ContainerTag,omitempty"`
	CreationTime           *string                                                                               `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	DataDisks              *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks            `json:"DataDisks,omitempty" xml:"DataDisks,omitempty" type:"Struct"`
	Description            *string                                                                               `json:"Description,omitempty" xml:"Description,omitempty"`
	Disks                  *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks                `json:"Disks,omitempty" xml:"Disks,omitempty" type:"Struct"`
	EndTime                *string                                                                               `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	ErrorCode              *string                                                                               `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	Frequency              *int32                                                                                `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	ImageId                *string                                                                               `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	ImageName              *string                                                                               `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	InstanceId             *string                                                                               `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	InstanceRamRole        *string                                                                               `json:"InstanceRamRole,omitempty" xml:"InstanceRamRole,omitempty"`
	InstanceType           *string                                                                               `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	JobId                  *string                                                                               `json:"JobId,omitempty" xml:"JobId,omitempty"`
	JobType                *int32                                                                                `json:"JobType,omitempty" xml:"JobType,omitempty"`
	LaunchCheckInstances   *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances `json:"LaunchCheckInstances,omitempty" xml:"LaunchCheckInstances,omitempty" type:"Struct"`
	LaunchTemplateId       *string                                                                               `json:"LaunchTemplateId,omitempty" xml:"LaunchTemplateId,omitempty"`
	LaunchTemplateVersion  *string                                                                               `json:"LaunchTemplateVersion,omitempty" xml:"LaunchTemplateVersion,omitempty"`
	LicenseType            *string                                                                               `json:"LicenseType,omitempty" xml:"LicenseType,omitempty"`
	MaxNumberOfImageToKeep *int32                                                                                `json:"MaxNumberOfImageToKeep,omitempty" xml:"MaxNumberOfImageToKeep,omitempty"`
	Name                   *string                                                                               `json:"Name,omitempty" xml:"Name,omitempty"`
	NetMode                *int32                                                                                `json:"NetMode,omitempty" xml:"NetMode,omitempty"`
	Progress               *float32                                                                              `json:"Progress,omitempty" xml:"Progress,omitempty"`
	RegionId               *string                                                                               `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ReplicationJobRuns     *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns   `json:"ReplicationJobRuns,omitempty" xml:"ReplicationJobRuns,omitempty" type:"Struct"`
	ReplicationParameters  *string                                                                               `json:"ReplicationParameters,omitempty" xml:"ReplicationParameters,omitempty"`
	ResourceGroupId        *string                                                                               `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	RunOnce                *bool                                                                                 `json:"RunOnce,omitempty" xml:"RunOnce,omitempty"`
	ScheduledStartTime     *string                                                                               `json:"ScheduledStartTime,omitempty" xml:"ScheduledStartTime,omitempty"`
	SourceId               *string                                                                               `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	StartTime              *string                                                                               `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	Status                 *string                                                                               `json:"Status,omitempty" xml:"Status,omitempty"`
	StatusInfo             *string                                                                               `json:"StatusInfo,omitempty" xml:"StatusInfo,omitempty"`
	SystemDiskParts        *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts      `json:"SystemDiskParts,omitempty" xml:"SystemDiskParts,omitempty" type:"Struct"`
	SystemDiskSize         *int32                                                                                `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	Tags                   *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags                 `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Struct"`
	TargetType             *string                                                                               `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	TransitionInstanceId   *string                                                                               `json:"TransitionInstanceId,omitempty" xml:"TransitionInstanceId,omitempty"`
	VSwitchId              *string                                                                               `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	ValidTime              *string                                                                               `json:"ValidTime,omitempty" xml:"ValidTime,omitempty"`
	VpcId                  *string                                                                               `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	WorkgroupId            *string                                                                               `json:"WorkgroupId,omitempty" xml:"WorkgroupId,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetBusinessStatus() *string {
	return s.BusinessStatus
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetContainerNamespace() *string {
	return s.ContainerNamespace
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetContainerRepository() *string {
	return s.ContainerRepository
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetContainerTag() *string {
	return s.ContainerTag
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetDataDisks() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks {
	return s.DataDisks
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetDescription() *string {
	return s.Description
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetDisks() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks {
	return s.Disks
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetFrequency() *int32 {
	return s.Frequency
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetInstanceRamRole() *string {
	return s.InstanceRamRole
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetInstanceType() *string {
	return s.InstanceType
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetJobId() *string {
	return s.JobId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetJobType() *int32 {
	return s.JobType
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetLaunchCheckInstances() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances {
	return s.LaunchCheckInstances
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetLaunchTemplateId() *string {
	return s.LaunchTemplateId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetLaunchTemplateVersion() *string {
	return s.LaunchTemplateVersion
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetLicenseType() *string {
	return s.LicenseType
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetMaxNumberOfImageToKeep() *int32 {
	return s.MaxNumberOfImageToKeep
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetName() *string {
	return s.Name
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetNetMode() *int32 {
	return s.NetMode
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetProgress() *float32 {
	return s.Progress
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetReplicationJobRuns() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns {
	return s.ReplicationJobRuns
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetReplicationParameters() *string {
	return s.ReplicationParameters
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetRunOnce() *bool {
	return s.RunOnce
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetScheduledStartTime() *string {
	return s.ScheduledStartTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetSourceId() *string {
	return s.SourceId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetStatus() *string {
	return s.Status
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetStatusInfo() *string {
	return s.StatusInfo
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetSystemDiskParts() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts {
	return s.SystemDiskParts
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetTags() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags {
	return s.Tags
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetTargetType() *string {
	return s.TargetType
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetTransitionInstanceId() *string {
	return s.TransitionInstanceId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetValidTime() *string {
	return s.ValidTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) GetWorkgroupId() *string {
	return s.WorkgroupId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetBusinessStatus(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.BusinessStatus = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetContainerNamespace(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ContainerNamespace = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetContainerRepository(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ContainerRepository = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetContainerTag(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ContainerTag = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetCreationTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.CreationTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetDataDisks(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.DataDisks = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetDescription(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Description = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetDisks(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Disks = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetEndTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.EndTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetErrorCode(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ErrorCode = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetFrequency(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Frequency = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetImageId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ImageId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetImageName(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ImageName = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetInstanceId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.InstanceId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetInstanceRamRole(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.InstanceRamRole = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetInstanceType(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.InstanceType = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetJobId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.JobId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetJobType(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.JobType = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetLaunchCheckInstances(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.LaunchCheckInstances = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetLaunchTemplateId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.LaunchTemplateId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetLaunchTemplateVersion(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.LaunchTemplateVersion = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetLicenseType(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.LicenseType = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetMaxNumberOfImageToKeep(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.MaxNumberOfImageToKeep = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetName(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Name = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetNetMode(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.NetMode = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetProgress(v float32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Progress = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetRegionId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.RegionId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetReplicationJobRuns(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ReplicationJobRuns = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetReplicationParameters(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ReplicationParameters = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetResourceGroupId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetRunOnce(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.RunOnce = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetScheduledStartTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ScheduledStartTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetSourceId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.SourceId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetStartTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.StartTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetStatus(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Status = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetStatusInfo(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.StatusInfo = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetSystemDiskParts(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.SystemDiskParts = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetSystemDiskSize(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.SystemDiskSize = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetTags(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.Tags = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetTargetType(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.TargetType = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetTransitionInstanceId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.TransitionInstanceId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetVSwitchId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.VSwitchId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetValidTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.ValidTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetVpcId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.VpcId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) SetWorkgroupId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob {
	s.WorkgroupId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJob) Validate() error {
	if s.DataDisks != nil {
		if err := s.DataDisks.Validate(); err != nil {
			return err
		}
	}
	if s.Disks != nil {
		if err := s.Disks.Validate(); err != nil {
			return err
		}
	}
	if s.LaunchCheckInstances != nil {
		if err := s.LaunchCheckInstances.Validate(); err != nil {
			return err
		}
	}
	if s.ReplicationJobRuns != nil {
		if err := s.ReplicationJobRuns.Validate(); err != nil {
			return err
		}
	}
	if s.SystemDiskParts != nil {
		if err := s.SystemDiskParts.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		if err := s.Tags.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks struct {
	DataDisk []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks) GetDataDisk() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk {
	return s.DataDisk
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks) SetDataDisk(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks {
	s.DataDisk = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisks) Validate() error {
	if s.DataDisk != nil {
		for _, item := range s.DataDisk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk struct {
	Index *int32                                                                                  `json:"Index,omitempty" xml:"Index,omitempty"`
	Parts *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts `json:"Parts,omitempty" xml:"Parts,omitempty" type:"Struct"`
	Size  *int32                                                                                  `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) GetIndex() *int32 {
	return s.Index
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) GetParts() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts {
	return s.Parts
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) SetIndex(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk {
	s.Index = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) SetParts(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk {
	s.Parts = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) SetSize(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk {
	s.Size = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDisk) Validate() error {
	if s.Parts != nil {
		if err := s.Parts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts struct {
	Part []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts) GetPart() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart {
	return s.Part
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts) SetPart(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts {
	s.Part = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskParts) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart struct {
	Block     *bool   `json:"Block,omitempty" xml:"Block,omitempty"`
	Device    *string `json:"Device,omitempty" xml:"Device,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) GetBlock() *bool {
	return s.Block
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) GetDevice() *string {
	return s.Device
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) SetBlock(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart {
	s.Block = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) SetDevice(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart {
	s.Device = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) SetSizeBytes(v int64) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDataDisksDataDiskPartsPart) Validate() error {
	return dara.Validate(s)
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks struct {
	Data   *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData   `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	System *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem `json:"System,omitempty" xml:"System,omitempty" type:"Struct"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) GetData() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData {
	return s.Data
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) GetSystem() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem {
	return s.System
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) SetData(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks {
	s.Data = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) SetSystem(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks {
	s.System = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisks) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	if s.System != nil {
		if err := s.System.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData struct {
	Data []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData) GetData() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData {
	return s.Data
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData) SetData(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData {
	s.Data = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksData) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData struct {
	DiskId *string                                                                             `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	LVM    *bool                                                                               `json:"LVM,omitempty" xml:"LVM,omitempty"`
	Parts  *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts `json:"Parts,omitempty" xml:"Parts,omitempty" type:"Struct"`
	Size   *int32                                                                              `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) GetLVM() *bool {
	return s.LVM
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) GetParts() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts {
	return s.Parts
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) GetSize() *int32 {
	return s.Size
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) SetDiskId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData {
	s.DiskId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) SetLVM(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData {
	s.LVM = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) SetParts(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData {
	s.Parts = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) SetSize(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData {
	s.Size = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataData) Validate() error {
	if s.Parts != nil {
		if err := s.Parts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts struct {
	Part []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts) GetPart() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart {
	return s.Part
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts) SetPart(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts {
	s.Part = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataParts) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart struct {
	Block     *bool   `json:"Block,omitempty" xml:"Block,omitempty"`
	Path      *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) GetBlock() *bool {
	return s.Block
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) GetPath() *string {
	return s.Path
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) SetBlock(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart {
	s.Block = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) SetPath(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart {
	s.Path = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) SetSizeBytes(v int64) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksDataDataPartsPart) Validate() error {
	return dara.Validate(s)
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem struct {
	DiskId *string                                                                           `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	LVM    *bool                                                                             `json:"LVM,omitempty" xml:"LVM,omitempty"`
	Parts  *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts `json:"Parts,omitempty" xml:"Parts,omitempty" type:"Struct"`
	Size   *int32                                                                            `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) GetLVM() *bool {
	return s.LVM
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) GetParts() *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts {
	return s.Parts
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) GetSize() *int32 {
	return s.Size
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) SetDiskId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem {
	s.DiskId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) SetLVM(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem {
	s.LVM = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) SetParts(v *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem {
	s.Parts = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) SetSize(v int32) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem {
	s.Size = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystem) Validate() error {
	if s.Parts != nil {
		if err := s.Parts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts struct {
	Part []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart `json:"Part,omitempty" xml:"Part,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts) GetPart() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart {
	return s.Part
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts) SetPart(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts {
	s.Part = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemParts) Validate() error {
	if s.Part != nil {
		for _, item := range s.Part {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart struct {
	Block     *bool   `json:"Block,omitempty" xml:"Block,omitempty"`
	Path      *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) GetBlock() *bool {
	return s.Block
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) GetPath() *string {
	return s.Path
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) SetBlock(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart {
	s.Block = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) SetPath(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart {
	s.Path = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) SetSizeBytes(v int64) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobDisksSystemPartsPart) Validate() error {
	return dara.Validate(s)
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances struct {
	LaunchCheckInstance []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance `json:"LaunchCheckInstance,omitempty" xml:"LaunchCheckInstance,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances) GetLaunchCheckInstance() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance {
	return s.LaunchCheckInstance
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances) SetLaunchCheckInstance(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances {
	s.LaunchCheckInstance = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstances) Validate() error {
	if s.LaunchCheckInstance != nil {
		for _, item := range s.LaunchCheckInstance {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance struct {
	// example:
	//
	// i-xxxxxx14hsjdf
	CheckInstanceId *string `json:"CheckInstanceId,omitempty" xml:"CheckInstanceId,omitempty"`
	// example:
	//
	// Running
	CheckStatus *string `json:"CheckStatus,omitempty" xml:"CheckStatus,omitempty"`
	// example:
	//
	// 2026-09-01T00:00:01Z
	CheckTime *string `json:"CheckTime,omitempty" xml:"CheckTime,omitempty"`
	// example:
	//
	// {"error_code":"InternalError"}
	ErrorInfo *string `json:"ErrorInfo,omitempty" xml:"ErrorInfo,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) GetCheckInstanceId() *string {
	return s.CheckInstanceId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) GetCheckStatus() *string {
	return s.CheckStatus
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) GetCheckTime() *string {
	return s.CheckTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) GetErrorInfo() *string {
	return s.ErrorInfo
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) SetCheckInstanceId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance {
	s.CheckInstanceId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) SetCheckStatus(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance {
	s.CheckStatus = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) SetCheckTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance {
	s.CheckTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) SetErrorInfo(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance {
	s.ErrorInfo = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobLaunchCheckInstancesLaunchCheckInstance) Validate() error {
	return dara.Validate(s)
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns struct {
	ReplicationJobRun []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun `json:"ReplicationJobRun,omitempty" xml:"ReplicationJobRun,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns) GetReplicationJobRun() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun {
	return s.ReplicationJobRun
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns) SetReplicationJobRun(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns {
	s.ReplicationJobRun = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRuns) Validate() error {
	if s.ReplicationJobRun != nil {
		for _, item := range s.ReplicationJobRun {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun struct {
	EndTime   *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	ImageId   *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	Type      *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) GetType() *string {
	return s.Type
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) SetEndTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun {
	s.EndTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) SetImageId(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun {
	s.ImageId = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) SetStartTime(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun {
	s.StartTime = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) SetType(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun {
	s.Type = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobReplicationJobRunsReplicationJobRun) Validate() error {
	return dara.Validate(s)
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts struct {
	SystemDiskPart []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart `json:"SystemDiskPart,omitempty" xml:"SystemDiskPart,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts) GetSystemDiskPart() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart {
	return s.SystemDiskPart
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts) SetSystemDiskPart(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts {
	s.SystemDiskPart = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskParts) Validate() error {
	if s.SystemDiskPart != nil {
		for _, item := range s.SystemDiskPart {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart struct {
	Block     *bool   `json:"Block,omitempty" xml:"Block,omitempty"`
	Device    *string `json:"Device,omitempty" xml:"Device,omitempty"`
	SizeBytes *int64  `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) GetBlock() *bool {
	return s.Block
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) GetDevice() *string {
	return s.Device
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) SetBlock(v bool) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart {
	s.Block = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) SetDevice(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart {
	s.Device = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) SetSizeBytes(v int64) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart {
	s.SizeBytes = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobSystemDiskPartsSystemDiskPart) Validate() error {
	return dara.Validate(s)
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags struct {
	Tag []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags) GetTag() []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag {
	return s.Tag
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags) SetTag(v []*DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags {
	s.Tag = v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTags) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag struct {
	Key   *string `json:"Key,omitempty" xml:"Key,omitempty"`
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) GoString() string {
	return s.String()
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) GetKey() *string {
	return s.Key
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) GetValue() *string {
	return s.Value
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) SetKey(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag {
	s.Key = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) SetValue(v string) *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag {
	s.Value = &v
	return s
}

func (s *DescribeReplicationJobsResponseBodyReplicationJobsReplicationJobTagsTag) Validate() error {
	return dara.Validate(s)
}
