// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetWorkspaceResponseBody
	GetCode() *string
	SetData(v *GetWorkspaceResponseBodyData) *GetWorkspaceResponseBody
	GetData() *GetWorkspaceResponseBodyData
	SetHttpStatusCode(v int32) *GetWorkspaceResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetWorkspaceResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetWorkspaceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetWorkspaceResponseBody
	GetSuccess() *bool
}

type GetWorkspaceResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The workspace details.
	Data *GetWorkspaceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-123456
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetWorkspaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBody) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceResponseBody) GetData() *GetWorkspaceResponseBodyData {
	return s.Data
}

func (s *GetWorkspaceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetWorkspaceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetWorkspaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWorkspaceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetWorkspaceResponseBody) SetCode(v string) *GetWorkspaceResponseBody {
	s.Code = &v
	return s
}

func (s *GetWorkspaceResponseBody) SetData(v *GetWorkspaceResponseBodyData) *GetWorkspaceResponseBody {
	s.Data = v
	return s
}

func (s *GetWorkspaceResponseBody) SetHttpStatusCode(v int32) *GetWorkspaceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetWorkspaceResponseBody) SetMessage(v string) *GetWorkspaceResponseBody {
	s.Message = &v
	return s
}

func (s *GetWorkspaceResponseBody) SetRequestId(v string) *GetWorkspaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWorkspaceResponseBody) SetSuccess(v bool) *GetWorkspaceResponseBody {
	s.Success = &v
	return s
}

func (s *GetWorkspaceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyData struct {
	// The authorization status of OSS storage.
	//
	// example:
	//
	// AUTHORIZED
	AuthorizationStatus *string `json:"authorizationStatus,omitempty" xml:"authorizationStatus,omitempty"`
	// The name of the private OSS bucket.
	//
	// example:
	//
	// bucket-001
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The creation time. The time is in RFC 3339 format. The Z at the end of the example indicates the UTC time zone.
	//
	// example:
	//
	// 2026-08-06T03:56:56Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// production-agents
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network configuration of the workspace.
	NetworkConfiguration *GetWorkspaceResponseBodyDataNetworkConfiguration `json:"networkConfiguration,omitempty" xml:"networkConfiguration,omitempty" type:"Struct"`
	// The ID of the region where the workspace is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The ID of the resource group to which the workspace belongs.
	//
	// example:
	//
	// rg-acfm1234567890
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The workspace status. Valid values: Initializing, InitializationFailed, Initialized, Deleting, and Deleted.
	//
	// example:
	//
	// Initialized
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The reason for the workspace status.
	//
	// example:
	//
	// InitializationFailed: VPC not found
	StatusReason *string `json:"statusReason,omitempty" xml:"statusReason,omitempty"`
	// The storage type of the workspace.
	//
	// example:
	//
	// PRIVATE
	StorageType *string `json:"storageType,omitempty" xml:"storageType,omitempty"`
	// The ID of the tenant to which the workspace belongs.
	//
	// example:
	//
	// tenant-123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// ws-123456
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetWorkspaceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyData) GetAuthorizationStatus() *string {
	return s.AuthorizationStatus
}

func (s *GetWorkspaceResponseBodyData) GetBucketName() *string {
	return s.BucketName
}

func (s *GetWorkspaceResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetWorkspaceResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetWorkspaceResponseBodyData) GetNetworkConfiguration() *GetWorkspaceResponseBodyDataNetworkConfiguration {
	return s.NetworkConfiguration
}

func (s *GetWorkspaceResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetWorkspaceResponseBodyData) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetWorkspaceResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetWorkspaceResponseBodyData) GetStatusReason() *string {
	return s.StatusReason
}

func (s *GetWorkspaceResponseBodyData) GetStorageType() *string {
	return s.StorageType
}

func (s *GetWorkspaceResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetWorkspaceResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetWorkspaceResponseBodyData) SetAuthorizationStatus(v string) *GetWorkspaceResponseBodyData {
	s.AuthorizationStatus = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetBucketName(v string) *GetWorkspaceResponseBodyData {
	s.BucketName = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetCreateTime(v string) *GetWorkspaceResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetName(v string) *GetWorkspaceResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetNetworkConfiguration(v *GetWorkspaceResponseBodyDataNetworkConfiguration) *GetWorkspaceResponseBodyData {
	s.NetworkConfiguration = v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetRegionId(v string) *GetWorkspaceResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetResourceGroupId(v string) *GetWorkspaceResponseBodyData {
	s.ResourceGroupId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetStatus(v string) *GetWorkspaceResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetStatusReason(v string) *GetWorkspaceResponseBodyData {
	s.StatusReason = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetStorageType(v string) *GetWorkspaceResponseBodyData {
	s.StorageType = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetTenantId(v string) *GetWorkspaceResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetWorkspaceId(v string) *GetWorkspaceResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) Validate() error {
	if s.NetworkConfiguration != nil {
		if err := s.NetworkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataNetworkConfiguration struct {
	// The private ingress access switch for the workspace. A value of true indicates that the feature is enabled, and a value of false indicates that the feature is disabled. This switch is independent of the enabled field in the user VPC network configuration.
	//
	// example:
	//
	// true
	PrivateIngressEnabled *bool `json:"privateIngressEnabled,omitempty" xml:"privateIngressEnabled,omitempty"`
	// Returns the target configuration value. Updating indicates that the change is still being executed, and UpdateFailed indicates that the change failed in the current round. This parameter only controls the platform public egress for the latest versions of managed and custom agents. It does not control fixed historical versions, model or MCP proxy egress, or the public egress of the user VPC.
	//
	// example:
	//
	// true
	PublicEgressEnabled *bool `json:"publicEgressEnabled,omitempty" xml:"publicEgressEnabled,omitempty"`
	// The public egress IP address of the workspace.
	//
	// example:
	//
	// 203.0.113.10
	PublicEgressIp *string `json:"publicEgressIp,omitempty" xml:"publicEgressIp,omitempty"`
	// Returns the target configuration value. Updating indicates that the change is in progress, and UpdateFailed indicates that the change failed. When this feature is disabled, the public endpoints of all agent endpoints in the workspace are disabled. When this feature is re-enabled, the original public endpoints are restored. INNER_DIRECT and user VPC endpoints are not affected. Collaboration and Element Web endpoints are not controlled by this feature.
	//
	// example:
	//
	// true
	PublicIngressEnabled *bool `json:"publicIngressEnabled,omitempty" xml:"publicIngressEnabled,omitempty"`
	// The user VPC network configuration.
	Vpc *GetWorkspaceResponseBodyDataNetworkConfigurationVpc `json:"vpc,omitempty" xml:"vpc,omitempty" type:"Struct"`
}

func (s GetWorkspaceResponseBodyDataNetworkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataNetworkConfiguration) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) GetPrivateIngressEnabled() *bool {
	return s.PrivateIngressEnabled
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) GetPublicEgressEnabled() *bool {
	return s.PublicEgressEnabled
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) GetPublicEgressIp() *string {
	return s.PublicEgressIp
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) GetPublicIngressEnabled() *bool {
	return s.PublicIngressEnabled
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) GetVpc() *GetWorkspaceResponseBodyDataNetworkConfigurationVpc {
	return s.Vpc
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) SetPrivateIngressEnabled(v bool) *GetWorkspaceResponseBodyDataNetworkConfiguration {
	s.PrivateIngressEnabled = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) SetPublicEgressEnabled(v bool) *GetWorkspaceResponseBodyDataNetworkConfiguration {
	s.PublicEgressEnabled = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) SetPublicEgressIp(v string) *GetWorkspaceResponseBodyDataNetworkConfiguration {
	s.PublicEgressIp = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) SetPublicIngressEnabled(v bool) *GetWorkspaceResponseBodyDataNetworkConfiguration {
	s.PublicIngressEnabled = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) SetVpc(v *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) *GetWorkspaceResponseBodyDataNetworkConfiguration {
	s.Vpc = v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfiguration) Validate() error {
	if s.Vpc != nil {
		if err := s.Vpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataNetworkConfigurationVpc struct {
	// The ID of the VPC egress security group.
	//
	// example:
	//
	// sg-bp1234567890
	EgressSecurityGroupId *string `json:"egressSecurityGroupId,omitempty" xml:"egressSecurityGroupId,omitempty"`
	// Specifies whether the VPC network is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The ID of the VPC ingress security group.
	//
	// example:
	//
	// sg-bp1234567890
	IngressSecurityGroupId *string `json:"ingressSecurityGroupId,omitempty" xml:"ingressSecurityGroupId,omitempty"`
	// The vSwitch IDs.
	VSwitchIds []*string `json:"vSwitchIds,omitempty" xml:"vSwitchIds,omitempty" type:"Repeated"`
	// The ID of the user VPC.
	//
	// example:
	//
	// vpc-bp1234567890
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataNetworkConfigurationVpc) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataNetworkConfigurationVpc) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) GetEgressSecurityGroupId() *string {
	return s.EgressSecurityGroupId
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) GetIngressSecurityGroupId() *string {
	return s.IngressSecurityGroupId
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) GetVpcId() *string {
	return s.VpcId
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) SetEgressSecurityGroupId(v string) *GetWorkspaceResponseBodyDataNetworkConfigurationVpc {
	s.EgressSecurityGroupId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) SetEnabled(v bool) *GetWorkspaceResponseBodyDataNetworkConfigurationVpc {
	s.Enabled = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) SetIngressSecurityGroupId(v string) *GetWorkspaceResponseBodyDataNetworkConfigurationVpc {
	s.IngressSecurityGroupId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) SetVSwitchIds(v []*string) *GetWorkspaceResponseBodyDataNetworkConfigurationVpc {
	s.VSwitchIds = v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) SetVpcId(v string) *GetWorkspaceResponseBodyDataNetworkConfigurationVpc {
	s.VpcId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataNetworkConfigurationVpc) Validate() error {
	return dara.Validate(s)
}
