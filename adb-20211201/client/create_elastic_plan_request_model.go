// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateElasticPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoScale(v bool) *CreateElasticPlanRequest
	GetAutoScale() *bool
	SetCronExpression(v string) *CreateElasticPlanRequest
	GetCronExpression() *string
	SetDBClusterId(v string) *CreateElasticPlanRequest
	GetDBClusterId() *string
	SetElasticPlanName(v string) *CreateElasticPlanRequest
	GetElasticPlanName() *string
	SetEnabled(v bool) *CreateElasticPlanRequest
	GetEnabled() *bool
	SetEndTime(v string) *CreateElasticPlanRequest
	GetEndTime() *string
	SetResourceGroupName(v string) *CreateElasticPlanRequest
	GetResourceGroupName() *string
	SetStartTime(v string) *CreateElasticPlanRequest
	GetStartTime() *string
	SetTargetSize(v string) *CreateElasticPlanRequest
	GetTargetSize() *string
	SetType(v string) *CreateElasticPlanRequest
	GetType() *string
}

type CreateElasticPlanRequest struct {
	// Specifies whether to enable **proportional elastic scaling for Elastic IO Units (EIUs)**.
	//
	// Valid values:
	//
	// - true: Enables the feature. After this feature is enabled, storage resources scale along with compute resources. You cannot specify the target specifications or cron expression.
	//
	// - false: Disables the feature.
	//
	// > - This parameter is required when Type is set to WORKER. Do not specify this parameter when Type is set to EXECUTOR.
	//
	// > - Each cluster supports only one storage elastic plan with proportional elastic scaling for EIUs enabled. After you enable this type of elastic plan, you cannot enable other storage elastic plans.
	//
	// example:
	//
	// false
	AutoScale *bool `json:"AutoScale,omitempty" xml:"AutoScale,omitempty"`
	// The cron expression that specifies the scaling cycle and scaling time of the elastic plan.
	//
	// > This parameter is required when the Type parameter is set to EXECUTOR.
	//
	// example:
	//
	// 0 20 14 	- 	- ?
	CronExpression *string `json:"CronExpression,omitempty" xml:"CronExpression,omitempty"`
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/454250.html) operation to query the cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-wz9509beptiz****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The name of the elastic plan.
	//
	// > The name must be 2 to 30 characters in length. It must start with a letter and can contain only letters, digits, and underscores (_).
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	ElasticPlanName *string `json:"ElasticPlanName,omitempty" xml:"ElasticPlanName,omitempty"`
	// Specifies whether to enable the elastic plan immediately after it is created.
	//
	// Valid values:
	//
	// - true: Enables the elastic plan immediately.
	//
	// - false: Does not enable the elastic plan.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The end time.
	//
	// > Specify the time in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2025-01-01T12:01:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The name of the resource group.
	//
	// > - If you want to create an elastic plan for an Interactive resource group (that is, an elastic plan for compute resources), you must specify the resource group name. If you want to create an elastic plan for Elastic IO Units (EIUs), you do not need to specify the resource group name.
	//
	// - You can call the [DescribeDBResourceGroup](https://help.aliyun.com/document_detail/459446.html) operation to query the resource group name of a specified cluster.
	//
	// example:
	//
	// test
	ResourceGroupName *string `json:"ResourceGroupName,omitempty" xml:"ResourceGroupName,omitempty"`
	// The start time.
	//
	// > Specify the time in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2022-01-01T12:01:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The target specifications.
	//
	// > - This parameter is required unless the elastic resource type is **Elastic IO Unit (EIU) elastic plan*	- and **proportional default scaling for EIUs*	- is enabled.
	//
	// > - You can call the [DescribeElasticPlanSpecifications](https://help.aliyun.com/document_detail/601278.html) operation to query the supported scaling specifications for elastic plans.
	//
	// example:
	//
	// 32ACU
	TargetSize *string `json:"TargetSize,omitempty" xml:"TargetSize,omitempty"`
	// The type of the elastic plan.
	//
	// Valid values:
	//
	// - EXECUTOR: Interactive resource group, which indicates compute resources.
	//
	// - WORKER: Elastic IO Units (EIUs).
	//
	// This parameter is required.
	//
	// example:
	//
	// EXECUTOR
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateElasticPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateElasticPlanRequest) GoString() string {
	return s.String()
}

func (s *CreateElasticPlanRequest) GetAutoScale() *bool {
	return s.AutoScale
}

func (s *CreateElasticPlanRequest) GetCronExpression() *string {
	return s.CronExpression
}

func (s *CreateElasticPlanRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CreateElasticPlanRequest) GetElasticPlanName() *string {
	return s.ElasticPlanName
}

func (s *CreateElasticPlanRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateElasticPlanRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateElasticPlanRequest) GetResourceGroupName() *string {
	return s.ResourceGroupName
}

func (s *CreateElasticPlanRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateElasticPlanRequest) GetTargetSize() *string {
	return s.TargetSize
}

func (s *CreateElasticPlanRequest) GetType() *string {
	return s.Type
}

func (s *CreateElasticPlanRequest) SetAutoScale(v bool) *CreateElasticPlanRequest {
	s.AutoScale = &v
	return s
}

func (s *CreateElasticPlanRequest) SetCronExpression(v string) *CreateElasticPlanRequest {
	s.CronExpression = &v
	return s
}

func (s *CreateElasticPlanRequest) SetDBClusterId(v string) *CreateElasticPlanRequest {
	s.DBClusterId = &v
	return s
}

func (s *CreateElasticPlanRequest) SetElasticPlanName(v string) *CreateElasticPlanRequest {
	s.ElasticPlanName = &v
	return s
}

func (s *CreateElasticPlanRequest) SetEnabled(v bool) *CreateElasticPlanRequest {
	s.Enabled = &v
	return s
}

func (s *CreateElasticPlanRequest) SetEndTime(v string) *CreateElasticPlanRequest {
	s.EndTime = &v
	return s
}

func (s *CreateElasticPlanRequest) SetResourceGroupName(v string) *CreateElasticPlanRequest {
	s.ResourceGroupName = &v
	return s
}

func (s *CreateElasticPlanRequest) SetStartTime(v string) *CreateElasticPlanRequest {
	s.StartTime = &v
	return s
}

func (s *CreateElasticPlanRequest) SetTargetSize(v string) *CreateElasticPlanRequest {
	s.TargetSize = &v
	return s
}

func (s *CreateElasticPlanRequest) SetType(v string) *CreateElasticPlanRequest {
	s.Type = &v
	return s
}

func (s *CreateElasticPlanRequest) Validate() error {
	return dara.Validate(s)
}
