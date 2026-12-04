// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRCInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeRCInstancesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeRCInstancesResponseBody
	GetPageSize() *int32
	SetRCInstances(v []*DescribeRCInstancesResponseBodyRCInstances) *DescribeRCInstancesResponseBody
	GetRCInstances() []*DescribeRCInstancesResponseBodyRCInstances
	SetRequestId(v string) *DescribeRCInstancesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeRCInstancesResponseBody
	GetTotalCount() *int32
}

type DescribeRCInstancesResponseBody struct {
	// The page number.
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
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The instance information.
	RCInstances []*DescribeRCInstancesResponseBodyRCInstances `json:"RCInstances,omitempty" xml:"RCInstances,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// E9DD55F4-1A5F-48CA-BA57-DFB3CA8C4C34
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeRCInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRCInstancesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeRCInstancesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRCInstancesResponseBody) GetRCInstances() []*DescribeRCInstancesResponseBodyRCInstances {
	return s.RCInstances
}

func (s *DescribeRCInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRCInstancesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeRCInstancesResponseBody) SetPageNumber(v int32) *DescribeRCInstancesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeRCInstancesResponseBody) SetPageSize(v int32) *DescribeRCInstancesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeRCInstancesResponseBody) SetRCInstances(v []*DescribeRCInstancesResponseBodyRCInstances) *DescribeRCInstancesResponseBody {
	s.RCInstances = v
	return s
}

func (s *DescribeRCInstancesResponseBody) SetRequestId(v string) *DescribeRCInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRCInstancesResponseBody) SetTotalCount(v int32) *DescribeRCInstancesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeRCInstancesResponseBody) Validate() error {
	if s.RCInstances != nil {
		for _, item := range s.RCInstances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRCInstancesResponseBodyRCInstances struct {
	// Specifies whether auto-renewal is enabled for the instance.
	AutoRenew *bool `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The ID of the RDS Custom container cluster to which the instance belongs.
	//
	// example:
	//
	// c463aaa89e2b84cacacfbf23c4867****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The name of the cluster.
	//
	// example:
	//
	// testrdscustom
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The number of vCPUs.
	//
	// example:
	//
	// 8
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// Specifies whether the instance can be added to an ACK cluster. If the parameter settings are **1**, the created instance can be added to an ACK cluster by calling the **AttachRCInstances*	- API operation to efficiently manage containerized applications. Valid values:
	//
	// - **1**: yes.
	//
	// - **0**: no. This is the default value.
	//
	// example:
	//
	// 0
	CreateMode *string `json:"CreateMode,omitempty" xml:"CreateMode,omitempty"`
	// The database type.
	//
	// example:
	//
	// rds_custom
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The deployment set ID.
	//
	// example:
	//
	// ds-bp14k1xvolvsy4z3****
	DeploymentSetId *string `json:"DeploymentSetId,omitempty" xml:"DeploymentSetId,omitempty"`
	// The description of the instance.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The hostname of the instance.
	//
	// example:
	//
	// testHostName
	EcsHostName *string `json:"EcsHostName,omitempty" xml:"EcsHostName,omitempty"`
	// The time when the instance expires. The time is displayed in UTC and follows the ISO 8601 standard in the `yyyy-MM-ddTHH:mm:ssZ` format.
	//
	// > The expiration time displayed in the console is 8 hours ahead of the UTC time.
	//
	// example:
	//
	// 2025-05-02T16:00:00Z
	ExpiredTime *string `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	// The time when the instance was created in GMT.
	//
	// example:
	//
	// 2023-03-22 07:56:53.0
	GmtCreated *string `json:"GmtCreated,omitempty" xml:"GmtCreated,omitempty"`
	// The IP address of the host.
	//
	// example:
	//
	// 172.16.XX.XX
	HostIp *string `json:"HostIp,omitempty" xml:"HostIp,omitempty"`
	// The hostname.
	//
	// example:
	//
	// i-2zeaiz4g9u23f40m****
	HostName *string `json:"HostName,omitempty" xml:"HostName,omitempty"`
	// The image ID.
	//
	// example:
	//
	// aliyun_3_x64_20G_alibase_20250117.vhd
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The billing method of the instance. Valid values:
	//
	// 	- **PrePaid**: subscription.
	//
	// 	- **PostPaid**: pay-as-you-go.
	//
	// example:
	//
	// PrePaid
	InstanceChargeType *string `json:"InstanceChargeType,omitempty" xml:"InstanceChargeType,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rm-2ze704f*****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance name.
	//
	// example:
	//
	// k8s-node
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The instance type.
	//
	// For more information, see [RDS Custom instance types](https://help.aliyun.com/document_detail/2844823.html).
	//
	// example:
	//
	// mysql.x2.xlarge.6cm
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The instance family.
	//
	// For more information, see [RDS Custom instance types](https://help.aliyun.com/document_detail/2844823.html).
	//
	// example:
	//
	// x.6cm
	InstanceTypeFamily *string `json:"InstanceTypeFamily,omitempty" xml:"InstanceTypeFamily,omitempty"`
	// The memory size. Unit: MiB.
	//
	// example:
	//
	// 16384
	Memory *int32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The node type. A value of **rds_vnode*	- indicates that the node is a container node.
	//
	// example:
	//
	// rds_vnode
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// The name of the operating system.
	//
	// example:
	//
	// CentOS 7.4 64-bit
	OSName *string `json:"OSName,omitempty" xml:"OSName,omitempty"`
	// The type of the operating system, which can be Windows Server or Linux. Valid values:
	//
	// - windows
	//
	// - linux
	//
	// example:
	//
	// linux
	OSType *string `json:"OSType,omitempty" xml:"OSType,omitempty"`
	// The public IP address of the instance.
	//
	// example:
	//
	// 121.89.XX.XX
	PublicIp *string `json:"PublicIp,omitempty" xml:"PublicIp,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The security group ID.
	//
	// example:
	//
	// sg-2vcbcivwfxiozhtp****
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The bidding policy for the pay-as-you-go instance. Valid values:
	//
	// - **NoSpot**: The instance is a regular pay-as-you-go instance.
	//
	// - **SpotAsPriceGo**: The system automatically places bids based on the current market price.
	//
	// example:
	//
	// NoSpot
	SpotStrategy *string `json:"SpotStrategy,omitempty" xml:"SpotStrategy,omitempty"`
	// The last start time of the instance. The time is displayed in UTC and follows the ISO 8601 standard in the `yyyy-MM-ddTHH:mmZ` format.
	//
	// example:
	//
	// 2017-12-10T04:04Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status of the instance. Valid values:
	//
	// - **Pending**: The instance is being created.
	//
	// - **Running**: The instance is running.
	//
	// - **Starting**: The instance is starting.
	//
	// - **Stopping**: The instance is being stopped.
	//
	// - **Stopped**: The instance is stopped.
	//
	// > The instance status returned by this operation may be delayed. If the status differs from the value returned by the **DescribeRCInstanceAttribute*	- operation, the value returned by the **DescribeRCInstanceAttribute*	- operation prevails.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The stop mode of the instance. KeepCharging indicates the standard stop mode. StopCharging indicates the economical stop mode. Not-applicable indicates that the instance does not support the economical stop mode.
	//
	// example:
	//
	// KeepCharging
	StoppedMode *string `json:"StoppedMode,omitempty" xml:"StoppedMode,omitempty"`
	// The details of the queried instances and tags.
	TagResources []*DescribeRCInstancesResponseBodyRCInstancesTagResources `json:"TagResources,omitempty" xml:"TagResources,omitempty" type:"Repeated"`
	// The details of the tags.
	Tags []*DescribeRCInstancesResponseBodyRCInstancesTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The VPC attributes.
	//
	// if can be null:
	// true
	VpcAttributes *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes `json:"VpcAttributes,omitempty" xml:"VpcAttributes,omitempty" type:"Struct"`
	// The ID of the virtual private cloud (VPC).
	//
	// example:
	//
	// vpc-uf6f7l4fg90****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-j
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeRCInstancesResponseBodyRCInstances) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstancesResponseBodyRCInstances) GoString() string {
	return s.String()
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetCpu() *int32 {
	return s.Cpu
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetCreateMode() *string {
	return s.CreateMode
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetDbType() *string {
	return s.DbType
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetDeploymentSetId() *string {
	return s.DeploymentSetId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetDescription() *string {
	return s.Description
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetEcsHostName() *string {
	return s.EcsHostName
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetExpiredTime() *string {
	return s.ExpiredTime
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetGmtCreated() *string {
	return s.GmtCreated
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetHostIp() *string {
	return s.HostIp
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetHostName() *string {
	return s.HostName
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetInstanceChargeType() *string {
	return s.InstanceChargeType
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetInstanceType() *string {
	return s.InstanceType
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetInstanceTypeFamily() *string {
	return s.InstanceTypeFamily
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetMemory() *int32 {
	return s.Memory
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetNodeType() *string {
	return s.NodeType
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetOSName() *string {
	return s.OSName
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetOSType() *string {
	return s.OSType
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetPublicIp() *string {
	return s.PublicIp
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetSpotStrategy() *string {
	return s.SpotStrategy
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetStatus() *string {
	return s.Status
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetStoppedMode() *string {
	return s.StoppedMode
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetTagResources() []*DescribeRCInstancesResponseBodyRCInstancesTagResources {
	return s.TagResources
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetTags() []*DescribeRCInstancesResponseBodyRCInstancesTags {
	return s.Tags
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetVpcAttributes() *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes {
	return s.VpcAttributes
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetAutoRenew(v bool) *DescribeRCInstancesResponseBodyRCInstances {
	s.AutoRenew = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetClusterId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.ClusterId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetClusterName(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.ClusterName = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetCpu(v int32) *DescribeRCInstancesResponseBodyRCInstances {
	s.Cpu = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetCreateMode(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.CreateMode = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetDbType(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.DbType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetDeploymentSetId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.DeploymentSetId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetDescription(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.Description = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetEcsHostName(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.EcsHostName = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetExpiredTime(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.ExpiredTime = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetGmtCreated(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.GmtCreated = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetHostIp(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.HostIp = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetHostName(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.HostName = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetImageId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.ImageId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetInstanceChargeType(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.InstanceChargeType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetInstanceId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.InstanceId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetInstanceName(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.InstanceName = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetInstanceType(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.InstanceType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetInstanceTypeFamily(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.InstanceTypeFamily = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetMemory(v int32) *DescribeRCInstancesResponseBodyRCInstances {
	s.Memory = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetNodeType(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.NodeType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetOSName(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.OSName = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetOSType(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.OSType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetPublicIp(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.PublicIp = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetRegionId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.RegionId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetSecurityGroupId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.SecurityGroupId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetSpotStrategy(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.SpotStrategy = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetStartTime(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.StartTime = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetStatus(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.Status = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetStoppedMode(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.StoppedMode = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetTagResources(v []*DescribeRCInstancesResponseBodyRCInstancesTagResources) *DescribeRCInstancesResponseBodyRCInstances {
	s.TagResources = v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetTags(v []*DescribeRCInstancesResponseBodyRCInstancesTags) *DescribeRCInstancesResponseBodyRCInstances {
	s.Tags = v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetVpcAttributes(v *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) *DescribeRCInstancesResponseBodyRCInstances {
	s.VpcAttributes = v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetVpcId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.VpcId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) SetZoneId(v string) *DescribeRCInstancesResponseBodyRCInstances {
	s.ZoneId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstances) Validate() error {
	if s.TagResources != nil {
		for _, item := range s.TagResources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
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
	if s.VpcAttributes != nil {
		if err := s.VpcAttributes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeRCInstancesResponseBodyRCInstancesTagResources struct {
	// The resource ID.
	//
	// example:
	//
	// rc-t8q22a87745hf8******
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource type. Valid values:
	//
	// - `ALIYUN::RDS::INSTANCE`: ApsaraDB RDS instance.
	//
	// - `ALIYUN::RDS::CUSTOM`: RDS Custom instance.
	//
	// example:
	//
	// ALIYUN::RDS::CUSTOM
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The tag key.
	//
	// example:
	//
	// testRC
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The tag value.
	//
	// example:
	//
	// test01
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
}

func (s DescribeRCInstancesResponseBodyRCInstancesTagResources) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstancesResponseBodyRCInstancesTagResources) GoString() string {
	return s.String()
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) GetResourceId() *string {
	return s.ResourceId
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) GetTagKey() *string {
	return s.TagKey
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) GetTagValue() *string {
	return s.TagValue
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) SetResourceId(v string) *DescribeRCInstancesResponseBodyRCInstancesTagResources {
	s.ResourceId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) SetResourceType(v string) *DescribeRCInstancesResponseBodyRCInstancesTagResources {
	s.ResourceType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) SetTagKey(v string) *DescribeRCInstancesResponseBodyRCInstancesTagResources {
	s.TagKey = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) SetTagValue(v string) *DescribeRCInstancesResponseBodyRCInstancesTagResources {
	s.TagValue = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTagResources) Validate() error {
	return dara.Validate(s)
}

type DescribeRCInstancesResponseBodyRCInstancesTags struct {
	// The resource ID.
	//
	// example:
	//
	// rc-t8q22a87745hf8******
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource type. Valid values:
	//
	// - `ALIYUN::RDS::INSTANCE`: ApsaraDB RDS instance.
	//
	// - `ALIYUN::RDS::CUSTOM`: RDS Custom instance.
	//
	// example:
	//
	// ALIYUN::RDS::CUSTOM
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The tag key.
	//
	// example:
	//
	// testRC
	TagKey *string `json:"TagKey,omitempty" xml:"TagKey,omitempty"`
	// The tag value.
	//
	// example:
	//
	// test01
	TagValue *string `json:"TagValue,omitempty" xml:"TagValue,omitempty"`
}

func (s DescribeRCInstancesResponseBodyRCInstancesTags) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstancesResponseBodyRCInstancesTags) GoString() string {
	return s.String()
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) GetResourceId() *string {
	return s.ResourceId
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) GetTagKey() *string {
	return s.TagKey
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) GetTagValue() *string {
	return s.TagValue
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) SetResourceId(v string) *DescribeRCInstancesResponseBodyRCInstancesTags {
	s.ResourceId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) SetResourceType(v string) *DescribeRCInstancesResponseBodyRCInstancesTags {
	s.ResourceType = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) SetTagKey(v string) *DescribeRCInstancesResponseBodyRCInstancesTags {
	s.TagKey = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) SetTagValue(v string) *DescribeRCInstancesResponseBodyRCInstancesTags {
	s.TagValue = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesTags) Validate() error {
	return dara.Validate(s)
}

type DescribeRCInstancesResponseBodyRCInstancesVpcAttributes struct {
	// A reserved parameter.
	//
	// example:
	//
	// None
	NatIpAddress *string `json:"NatIpAddress,omitempty" xml:"NatIpAddress,omitempty"`
	// The private IP address.
	PrivateIpAddress []*string `json:"PrivateIpAddress,omitempty" xml:"PrivateIpAddress,omitempty" type:"Repeated"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-bp1nb3pv03878tgnj****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-uf6f7l4fg90****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) String() string {
	return dara.Prettify(s)
}

func (s DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) GoString() string {
	return s.String()
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) GetNatIpAddress() *string {
	return s.NatIpAddress
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) GetPrivateIpAddress() []*string {
	return s.PrivateIpAddress
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) SetNatIpAddress(v string) *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes {
	s.NatIpAddress = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) SetPrivateIpAddress(v []*string) *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes {
	s.PrivateIpAddress = v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) SetVSwitchId(v string) *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes {
	s.VSwitchId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) SetVpcId(v string) *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes {
	s.VpcId = &v
	return s
}

func (s *DescribeRCInstancesResponseBodyRCInstancesVpcAttributes) Validate() error {
	return dara.Validate(s)
}
