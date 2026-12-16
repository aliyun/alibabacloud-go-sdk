// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iJobSpec interface {
	dara.Model
	String() string
	GoString() string
	SetAssignNodeSpec(v *AssignNodeSpec) *JobSpec
	GetAssignNodeSpec() *AssignNodeSpec
	SetAutoScalingSpec(v *AutoScalingSpec) *JobSpec
	GetAutoScalingSpec() *AutoScalingSpec
	SetConsiderInSuccessPolicy(v bool) *JobSpec
	GetConsiderInSuccessPolicy() *bool
	SetDriver(v string) *JobSpec
	GetDriver() *string
	SetEcsSpec(v string) *JobSpec
	GetEcsSpec() *string
	SetElasticSpotSpecs(v []*ElasticSpotSpec) *JobSpec
	GetElasticSpotSpecs() []*ElasticSpotSpec
	SetExtraPodSpec(v *ExtraPodSpec) *JobSpec
	GetExtraPodSpec() *ExtraPodSpec
	SetHyperNodeSchedulingConfig(v *HyperNodeSchedulingConfig) *JobSpec
	GetHyperNodeSchedulingConfig() *HyperNodeSchedulingConfig
	SetImage(v string) *JobSpec
	GetImage() *string
	SetImageConfig(v *ImageConfig) *JobSpec
	GetImageConfig() *ImageConfig
	SetIsCheif(v bool) *JobSpec
	GetIsCheif() *bool
	SetIsChief(v bool) *JobSpec
	GetIsChief() *bool
	SetLocalMountSpecs(v []*LocalMountSpec) *JobSpec
	GetLocalMountSpecs() []*LocalMountSpec
	SetOversoldType(v string) *JobSpec
	GetOversoldType() *string
	SetPodCount(v int64) *JobSpec
	GetPodCount() *int64
	SetQuotaId(v string) *JobSpec
	GetQuotaId() *string
	SetResourceConfig(v *ResourceConfig) *JobSpec
	GetResourceConfig() *ResourceConfig
	SetRestartPolicy(v string) *JobSpec
	GetRestartPolicy() *string
	SetRestartScope(v string) *JobSpec
	GetRestartScope() *string
	SetServiceSpec(v *ServiceSpec) *JobSpec
	GetServiceSpec() *ServiceSpec
	SetSpotSpec(v *SpotSpec) *JobSpec
	GetSpotSpec() *SpotSpec
	SetStartupDependencies(v []*StartupDependency) *JobSpec
	GetStartupDependencies() []*StartupDependency
	SetSystemDisk(v *SystemDisk) *JobSpec
	GetSystemDisk() *SystemDisk
	SetType(v string) *JobSpec
	GetType() *string
	SetUseSpotInstance(v bool) *JobSpec
	GetUseSpotInstance() *bool
	SetUserCommand(v string) *JobSpec
	GetUserCommand() *string
}

type JobSpec struct {
	// The designated node scheduling configuration.
	AssignNodeSpec *AssignNodeSpec `json:"AssignNodeSpec,omitempty" xml:"AssignNodeSpec,omitempty"`
	// The automatic scaling configuration.
	AutoScalingSpec *AutoScalingSpec `json:"AutoScalingSpec,omitempty" xml:"AutoScalingSpec,omitempty"`
	// Specifies whether to consider this role when determining job success. This parameter takes effect only when the success policy is set to Partial.
	ConsiderInSuccessPolicy *bool `json:"ConsiderInSuccessPolicy,omitempty" xml:"ConsiderInSuccessPolicy,omitempty"`
	// The GPU driver version used by the job.
	//
	// example:
	//
	// 535.54.03
	Driver *string `json:"Driver,omitempty" xml:"Driver,omitempty"`
	// The hardware specifications of the worker. For a detailed list of specifications, refer to [PAI-DLC billing](https://help.aliyun.com/document_detail/171758.html).	Notice: Prices vary by specification.
	//
	// example:
	//
	// ecs.c6.large
	EcsSpec *string `json:"EcsSpec,omitempty" xml:"EcsSpec,omitempty"`
	// The list of candidate instance specifications for elastic spot bidding for this role.
	ElasticSpotSpecs []*ElasticSpotSpec `json:"ElasticSpotSpecs,omitempty" xml:"ElasticSpotSpecs,omitempty" type:"Repeated"`
	// The additional pod configuration.
	ExtraPodSpec *ExtraPodSpec `json:"ExtraPodSpec,omitempty" xml:"ExtraPodSpec,omitempty"`
	// The hypernode scheduling configuration for this role.
	HyperNodeSchedulingConfig *HyperNodeSchedulingConfig `json:"HyperNodeSchedulingConfig,omitempty" xml:"HyperNodeSchedulingConfig,omitempty"`
	// The runtime image URL for this type of worker. You can call [ListImages](https://help.aliyun.com/document_detail/449118.html) to obtain images provided by the PAI platform. You can also specify a third-party public image.
	//
	// example:
	//
	// registry-vpc.cn-hangzhou.aliyuncs.com/cloud-dsw/tensorflow:1.12PAI-gpu-py36-cu101-ubuntu18.04
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The private image configuration.
	ImageConfig *ImageConfig `json:"ImageConfig,omitempty" xml:"ImageConfig,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated due to a spelling error.
	IsCheif *bool `json:"IsCheif,omitempty" xml:"IsCheif,omitempty"`
	// Specifies whether this role is the Chief role. Only one Chief role is allowed.
	IsChief *bool `json:"IsChief,omitempty" xml:"IsChief,omitempty"`
	// The list of local mount configurations.
	LocalMountSpecs []*LocalMountSpec `json:"LocalMountSpecs,omitempty" xml:"LocalMountSpecs,omitempty" type:"Repeated"`
	// The usage type of idle resources.
	//
	// example:
	//
	// AcceptQuotaOverSold
	OversoldType *string `json:"OversoldType,omitempty" xml:"OversoldType,omitempty"`
	// The number of replicas.
	//
	// example:
	//
	// 1
	PodCount *int64 `json:"PodCount,omitempty" xml:"PodCount,omitempty"`
	// The ID of the resource quota used by the job.
	//
	// example:
	//
	// quota12345
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// The resource configuration.
	ResourceConfig *ResourceConfig `json:"ResourceConfig,omitempty" xml:"ResourceConfig,omitempty"`
	// The restart policy. Valid values: Always, Never, OnFailure, and ExitCode.
	//
	// example:
	//
	// ExitCode
	RestartPolicy *string `json:"RestartPolicy,omitempty" xml:"RestartPolicy,omitempty"`
	// Applies only to asynchronous CustomJobs. Valid values:
	//
	// - Pod: Rebuilds only the failed pod.
	//
	// - Role: Rebuilds all pods of the failed role.
	//
	// - Job: Rebuilds the entire job.
	//
	// If you do not specify this parameter, the job-level recovery behavior is used.
	//
	// example:
	//
	// Role
	RestartScope *string `json:"RestartScope,omitempty" xml:"RestartScope,omitempty"`
	// The service configuration.
	ServiceSpec *ServiceSpec `json:"ServiceSpec,omitempty" xml:"ServiceSpec,omitempty"`
	// The spot instance configuration.
	SpotSpec *SpotSpec `json:"SpotSpec,omitempty" xml:"SpotSpec,omitempty"`
	// The dependencies required before this role starts.
	StartupDependencies []*StartupDependency `json:"StartupDependencies,omitempty" xml:"StartupDependencies,omitempty" type:"Repeated"`
	// The system cloud disk configuration for the job replicas.
	SystemDisk *SystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty"`
	// The type. The type is closely related to the job type. Different job types support different worker types.
	//
	// - **TFJob**: Supports Chief, PS, Worker, Evaluator, and GraphLearn.
	//
	// - **PyTorchJob**: Supports Worker and Master.
	//
	// - **XGBoostJob**: Supports Worker and Master.
	//
	// - **OneFlowJob**: Supports Worker and Master.
	//
	// - **ElasticBatch**: Supports Worker and Master.
	//
	// - **RayJob**: Supports Head, Worker, and Worker[-xxx].
	//
	// The Master role in PyTorchJob, XGBoostJob, OneFlowJob, and ElasticBatch is optional. If it is not specified, the system automatically assigns the first Worker node as the Master.
	//
	// example:
	//
	// Worker
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// Deprecated
	//
	// Specifies whether to use spot instances.
	//
	// example:
	//
	// false
	UseSpotInstance *bool `json:"UseSpotInstance,omitempty" xml:"UseSpotInstance,omitempty"`
	// The role-level startup command.
	//
	// example:
	//
	// python train.py
	UserCommand *string `json:"UserCommand,omitempty" xml:"UserCommand,omitempty"`
}

func (s JobSpec) String() string {
	return dara.Prettify(s)
}

func (s JobSpec) GoString() string {
	return s.String()
}

func (s *JobSpec) GetAssignNodeSpec() *AssignNodeSpec {
	return s.AssignNodeSpec
}

func (s *JobSpec) GetAutoScalingSpec() *AutoScalingSpec {
	return s.AutoScalingSpec
}

func (s *JobSpec) GetConsiderInSuccessPolicy() *bool {
	return s.ConsiderInSuccessPolicy
}

func (s *JobSpec) GetDriver() *string {
	return s.Driver
}

func (s *JobSpec) GetEcsSpec() *string {
	return s.EcsSpec
}

func (s *JobSpec) GetElasticSpotSpecs() []*ElasticSpotSpec {
	return s.ElasticSpotSpecs
}

func (s *JobSpec) GetExtraPodSpec() *ExtraPodSpec {
	return s.ExtraPodSpec
}

func (s *JobSpec) GetHyperNodeSchedulingConfig() *HyperNodeSchedulingConfig {
	return s.HyperNodeSchedulingConfig
}

func (s *JobSpec) GetImage() *string {
	return s.Image
}

func (s *JobSpec) GetImageConfig() *ImageConfig {
	return s.ImageConfig
}

func (s *JobSpec) GetIsCheif() *bool {
	return s.IsCheif
}

func (s *JobSpec) GetIsChief() *bool {
	return s.IsChief
}

func (s *JobSpec) GetLocalMountSpecs() []*LocalMountSpec {
	return s.LocalMountSpecs
}

func (s *JobSpec) GetOversoldType() *string {
	return s.OversoldType
}

func (s *JobSpec) GetPodCount() *int64 {
	return s.PodCount
}

func (s *JobSpec) GetQuotaId() *string {
	return s.QuotaId
}

func (s *JobSpec) GetResourceConfig() *ResourceConfig {
	return s.ResourceConfig
}

func (s *JobSpec) GetRestartPolicy() *string {
	return s.RestartPolicy
}

func (s *JobSpec) GetRestartScope() *string {
	return s.RestartScope
}

func (s *JobSpec) GetServiceSpec() *ServiceSpec {
	return s.ServiceSpec
}

func (s *JobSpec) GetSpotSpec() *SpotSpec {
	return s.SpotSpec
}

func (s *JobSpec) GetStartupDependencies() []*StartupDependency {
	return s.StartupDependencies
}

func (s *JobSpec) GetSystemDisk() *SystemDisk {
	return s.SystemDisk
}

func (s *JobSpec) GetType() *string {
	return s.Type
}

func (s *JobSpec) GetUseSpotInstance() *bool {
	return s.UseSpotInstance
}

func (s *JobSpec) GetUserCommand() *string {
	return s.UserCommand
}

func (s *JobSpec) SetAssignNodeSpec(v *AssignNodeSpec) *JobSpec {
	s.AssignNodeSpec = v
	return s
}

func (s *JobSpec) SetAutoScalingSpec(v *AutoScalingSpec) *JobSpec {
	s.AutoScalingSpec = v
	return s
}

func (s *JobSpec) SetConsiderInSuccessPolicy(v bool) *JobSpec {
	s.ConsiderInSuccessPolicy = &v
	return s
}

func (s *JobSpec) SetDriver(v string) *JobSpec {
	s.Driver = &v
	return s
}

func (s *JobSpec) SetEcsSpec(v string) *JobSpec {
	s.EcsSpec = &v
	return s
}

func (s *JobSpec) SetElasticSpotSpecs(v []*ElasticSpotSpec) *JobSpec {
	s.ElasticSpotSpecs = v
	return s
}

func (s *JobSpec) SetExtraPodSpec(v *ExtraPodSpec) *JobSpec {
	s.ExtraPodSpec = v
	return s
}

func (s *JobSpec) SetHyperNodeSchedulingConfig(v *HyperNodeSchedulingConfig) *JobSpec {
	s.HyperNodeSchedulingConfig = v
	return s
}

func (s *JobSpec) SetImage(v string) *JobSpec {
	s.Image = &v
	return s
}

func (s *JobSpec) SetImageConfig(v *ImageConfig) *JobSpec {
	s.ImageConfig = v
	return s
}

func (s *JobSpec) SetIsCheif(v bool) *JobSpec {
	s.IsCheif = &v
	return s
}

func (s *JobSpec) SetIsChief(v bool) *JobSpec {
	s.IsChief = &v
	return s
}

func (s *JobSpec) SetLocalMountSpecs(v []*LocalMountSpec) *JobSpec {
	s.LocalMountSpecs = v
	return s
}

func (s *JobSpec) SetOversoldType(v string) *JobSpec {
	s.OversoldType = &v
	return s
}

func (s *JobSpec) SetPodCount(v int64) *JobSpec {
	s.PodCount = &v
	return s
}

func (s *JobSpec) SetQuotaId(v string) *JobSpec {
	s.QuotaId = &v
	return s
}

func (s *JobSpec) SetResourceConfig(v *ResourceConfig) *JobSpec {
	s.ResourceConfig = v
	return s
}

func (s *JobSpec) SetRestartPolicy(v string) *JobSpec {
	s.RestartPolicy = &v
	return s
}

func (s *JobSpec) SetRestartScope(v string) *JobSpec {
	s.RestartScope = &v
	return s
}

func (s *JobSpec) SetServiceSpec(v *ServiceSpec) *JobSpec {
	s.ServiceSpec = v
	return s
}

func (s *JobSpec) SetSpotSpec(v *SpotSpec) *JobSpec {
	s.SpotSpec = v
	return s
}

func (s *JobSpec) SetStartupDependencies(v []*StartupDependency) *JobSpec {
	s.StartupDependencies = v
	return s
}

func (s *JobSpec) SetSystemDisk(v *SystemDisk) *JobSpec {
	s.SystemDisk = v
	return s
}

func (s *JobSpec) SetType(v string) *JobSpec {
	s.Type = &v
	return s
}

func (s *JobSpec) SetUseSpotInstance(v bool) *JobSpec {
	s.UseSpotInstance = &v
	return s
}

func (s *JobSpec) SetUserCommand(v string) *JobSpec {
	s.UserCommand = &v
	return s
}

func (s *JobSpec) Validate() error {
	if s.AssignNodeSpec != nil {
		if err := s.AssignNodeSpec.Validate(); err != nil {
			return err
		}
	}
	if s.AutoScalingSpec != nil {
		if err := s.AutoScalingSpec.Validate(); err != nil {
			return err
		}
	}
	if s.ElasticSpotSpecs != nil {
		for _, item := range s.ElasticSpotSpecs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ExtraPodSpec != nil {
		if err := s.ExtraPodSpec.Validate(); err != nil {
			return err
		}
	}
	if s.HyperNodeSchedulingConfig != nil {
		if err := s.HyperNodeSchedulingConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ImageConfig != nil {
		if err := s.ImageConfig.Validate(); err != nil {
			return err
		}
	}
	if s.LocalMountSpecs != nil {
		for _, item := range s.LocalMountSpecs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ResourceConfig != nil {
		if err := s.ResourceConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceSpec != nil {
		if err := s.ServiceSpec.Validate(); err != nil {
			return err
		}
	}
	if s.SpotSpec != nil {
		if err := s.SpotSpec.Validate(); err != nil {
			return err
		}
	}
	if s.StartupDependencies != nil {
		for _, item := range s.StartupDependencies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}
