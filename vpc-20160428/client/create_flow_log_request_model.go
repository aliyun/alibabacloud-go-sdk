// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFlowLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAggregationInterval(v int32) *CreateFlowLogRequest
	GetAggregationInterval() *int32
	SetDescription(v string) *CreateFlowLogRequest
	GetDescription() *string
	SetFlowLogName(v string) *CreateFlowLogRequest
	GetFlowLogName() *string
	SetIpVersion(v string) *CreateFlowLogRequest
	GetIpVersion() *string
	SetLogFormat(v string) *CreateFlowLogRequest
	GetLogFormat() *string
	SetLogStoreName(v string) *CreateFlowLogRequest
	GetLogStoreName() *string
	SetOwnerAccount(v string) *CreateFlowLogRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *CreateFlowLogRequest
	GetOwnerId() *int64
	SetProjectName(v string) *CreateFlowLogRequest
	GetProjectName() *string
	SetRegionId(v string) *CreateFlowLogRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateFlowLogRequest
	GetResourceGroupId() *string
	SetResourceId(v string) *CreateFlowLogRequest
	GetResourceId() *string
	SetResourceOwnerAccount(v string) *CreateFlowLogRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateFlowLogRequest
	GetResourceOwnerId() *int64
	SetResourceType(v string) *CreateFlowLogRequest
	GetResourceType() *string
	SetTag(v []*CreateFlowLogRequestTag) *CreateFlowLogRequest
	GetTag() []*CreateFlowLogRequestTag
	SetTrafficPath(v []*string) *CreateFlowLogRequest
	GetTrafficPath() []*string
	SetTrafficType(v string) *CreateFlowLogRequest
	GetTrafficType() *string
}

type CreateFlowLogRequest struct {
	// The sampling interval of the flow log. Unit: minutes. Valid values: **1**, **5**, and **10*	- (default).
	//
	// example:
	//
	// 10
	AggregationInterval *int32 `json:"AggregationInterval,omitempty" xml:"AggregationInterval,omitempty"`
	// The description of the flow log.
	//
	// The description must be 1 to 256 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// This is my Flowlog.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the flow log.
	//
	// The name must be 1 to 128 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// myFlowlog
	FlowLogName *string `json:"FlowLogName,omitempty" xml:"FlowLogName,omitempty"`
	// The IP version of the traffic captured by the flow log.
	//
	// example:
	//
	// IPv4
	IpVersion *string `json:"IpVersion,omitempty" xml:"IpVersion,omitempty"`
	// The custom log field format of the flow log. The format consists of one or more `${field_name}` variables separated by spaces. The fields cannot be duplicated and must be supported. If this parameter is left empty or set to `DEFAULT`, the default log fields are used. Supported fields: account-id, vpc-id, vswitch-id, vm-id, eni-id, start, end, srcaddr, srcport, dstaddr, dstport, packets, bytes, direction, protocol, action, traffic_path, type, log-status, tcp-flags, flow-encryption, and version. The flow-encryption field is an encrypted field and can be used only after it is separately enabled. The format can be up to 512 characters in length.
	//
	// example:
	//
	// ${account-id} ${vpc-id} ${srcaddr} ${dstaddr}
	LogFormat *string `json:"LogFormat,omitempty" xml:"LogFormat,omitempty"`
	// The name of the Logstore that stores the captured traffic.
	//
	// - The Logstore name can contain only lowercase letters, digits, hyphens (-), and underscores (_).
	//
	// - The name must start and end with a lowercase letter or a digit.
	//
	// - The name must be 3 to 63 characters in length.
	//
	// - This parameter must be configured together with ProjectName. If ProjectName, LogStoreName, and TrafficAnalyzerId are all left empty, the system returns the MissingParam.TrafficAnalyzerIdOrLogProjectOrLogStore error.
	//
	// example:
	//
	// FlowLogStore
	LogStoreName *string `json:"LogStoreName,omitempty" xml:"LogStoreName,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The name of the Simple Log Service project that manages the captured traffic.
	//
	// - The project name can contain only lowercase letters, digits, and hyphens (-).
	//
	// - The name must start and end with a lowercase letter or a digit.
	//
	// - The name must be 3 to 63 characters in length.
	//
	// - This parameter must be configured together with LogStoreName. If ProjectName, LogStoreName, and TrafficAnalyzerId are all left empty, the system returns the MissingParam.TrafficAnalyzerIdOrLogProjectOrLogStore error.
	//
	// example:
	//
	// FlowLogProject
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The region ID of the flow log. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/448570.html) operation to obtain the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-qingdao
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmxazdjdhd****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The ID of the resource whose traffic you want to capture.
	//
	// This parameter is required.
	//
	// example:
	//
	// eni-askldfas****
	ResourceId           *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The type of the resource whose traffic you want to capture. Valid values:
	//
	// - **NetworkInterface**: elastic network interfaces (ENIs).
	//
	//
	//
	// - **VSwitch**: all elastic network interfaces (ENIs) in the vSwitch.
	//
	//
	//
	// - **VPC**: all elastic network interfaces (ENIs) in the virtual private cloud (VPC).
	//
	// This parameter is required.
	//
	// example:
	//
	// NetworkInterface
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The tags of the resource.
	Tag []*CreateFlowLogRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The traffic path to capture. Valid values:
	//
	// - **all*	- (default): captures all traffic.
	//
	// -   **internetGateway**: captures traffic that accesses the Internet.
	//
	// -   **natGateway**: captures traffic through NAT gateway.
	//
	// -   **vpnGateway**: captures traffic through VPN gateway.
	//
	// -   **transitRouter**: captures traffic through TR.
	//
	// -   **gatewayEndpoint**: captures traffic through gateway endpoint.
	//
	// -   **vbr**: captures traffic through VBR.
	//
	// -   **ecr**: captures traffic through ECR.
	//
	// -   **ipv4Gateway**: captures traffic that accesses the Internet through the IPv4 gateway.
	//
	// -   **gatewayLoadBalancerEndpoint**: captures traffic through GWLB endpoint (Gateway Load Balancer endpoint (GWLBe)).
	TrafficPath []*string `json:"TrafficPath,omitempty" xml:"TrafficPath,omitempty" type:"Repeated"`
	// The traffic type to capture. Valid values:
	//
	// - **All**: all traffic.
	//
	//
	//
	// - **Allow**: traffic allowed by access control.
	//
	//
	//
	// - **Drop**: traffic that access control rules deny.
	//
	// This parameter is required.
	//
	// example:
	//
	// All
	TrafficType *string `json:"TrafficType,omitempty" xml:"TrafficType,omitempty"`
}

func (s CreateFlowLogRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFlowLogRequest) GoString() string {
	return s.String()
}

func (s *CreateFlowLogRequest) GetAggregationInterval() *int32 {
	return s.AggregationInterval
}

func (s *CreateFlowLogRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateFlowLogRequest) GetFlowLogName() *string {
	return s.FlowLogName
}

func (s *CreateFlowLogRequest) GetIpVersion() *string {
	return s.IpVersion
}

func (s *CreateFlowLogRequest) GetLogFormat() *string {
	return s.LogFormat
}

func (s *CreateFlowLogRequest) GetLogStoreName() *string {
	return s.LogStoreName
}

func (s *CreateFlowLogRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *CreateFlowLogRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateFlowLogRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateFlowLogRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateFlowLogRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateFlowLogRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *CreateFlowLogRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateFlowLogRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateFlowLogRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *CreateFlowLogRequest) GetTag() []*CreateFlowLogRequestTag {
	return s.Tag
}

func (s *CreateFlowLogRequest) GetTrafficPath() []*string {
	return s.TrafficPath
}

func (s *CreateFlowLogRequest) GetTrafficType() *string {
	return s.TrafficType
}

func (s *CreateFlowLogRequest) SetAggregationInterval(v int32) *CreateFlowLogRequest {
	s.AggregationInterval = &v
	return s
}

func (s *CreateFlowLogRequest) SetDescription(v string) *CreateFlowLogRequest {
	s.Description = &v
	return s
}

func (s *CreateFlowLogRequest) SetFlowLogName(v string) *CreateFlowLogRequest {
	s.FlowLogName = &v
	return s
}

func (s *CreateFlowLogRequest) SetIpVersion(v string) *CreateFlowLogRequest {
	s.IpVersion = &v
	return s
}

func (s *CreateFlowLogRequest) SetLogFormat(v string) *CreateFlowLogRequest {
	s.LogFormat = &v
	return s
}

func (s *CreateFlowLogRequest) SetLogStoreName(v string) *CreateFlowLogRequest {
	s.LogStoreName = &v
	return s
}

func (s *CreateFlowLogRequest) SetOwnerAccount(v string) *CreateFlowLogRequest {
	s.OwnerAccount = &v
	return s
}

func (s *CreateFlowLogRequest) SetOwnerId(v int64) *CreateFlowLogRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateFlowLogRequest) SetProjectName(v string) *CreateFlowLogRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateFlowLogRequest) SetRegionId(v string) *CreateFlowLogRequest {
	s.RegionId = &v
	return s
}

func (s *CreateFlowLogRequest) SetResourceGroupId(v string) *CreateFlowLogRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateFlowLogRequest) SetResourceId(v string) *CreateFlowLogRequest {
	s.ResourceId = &v
	return s
}

func (s *CreateFlowLogRequest) SetResourceOwnerAccount(v string) *CreateFlowLogRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateFlowLogRequest) SetResourceOwnerId(v int64) *CreateFlowLogRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateFlowLogRequest) SetResourceType(v string) *CreateFlowLogRequest {
	s.ResourceType = &v
	return s
}

func (s *CreateFlowLogRequest) SetTag(v []*CreateFlowLogRequestTag) *CreateFlowLogRequest {
	s.Tag = v
	return s
}

func (s *CreateFlowLogRequest) SetTrafficPath(v []*string) *CreateFlowLogRequest {
	s.TrafficPath = v
	return s
}

func (s *CreateFlowLogRequest) SetTrafficType(v string) *CreateFlowLogRequest {
	s.TrafficType = &v
	return s
}

func (s *CreateFlowLogRequest) Validate() error {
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

type CreateFlowLogRequestTag struct {
	// The tag key of the resource. You can specify up to 20 tag keys. If you specify this parameter, do not enter an empty string.
	//
	// A tag key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceDept
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource. You can specify up to 20 tag values. If you specify this parameter, you can enter an empty string.
	//
	// A tag value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceJoshua
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateFlowLogRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateFlowLogRequestTag) GoString() string {
	return s.String()
}

func (s *CreateFlowLogRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateFlowLogRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateFlowLogRequestTag) SetKey(v string) *CreateFlowLogRequestTag {
	s.Key = &v
	return s
}

func (s *CreateFlowLogRequestTag) SetValue(v string) *CreateFlowLogRequestTag {
	s.Value = &v
	return s
}

func (s *CreateFlowLogRequestTag) Validate() error {
	return dara.Validate(s)
}
