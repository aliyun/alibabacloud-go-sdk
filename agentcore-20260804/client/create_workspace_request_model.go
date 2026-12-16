// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateWorkspaceRequestBody) *CreateWorkspaceRequest
	GetBody() *CreateWorkspaceRequestBody
	SetClientToken(v string) *CreateWorkspaceRequest
	GetClientToken() *string
	SetRegionId(v string) *CreateWorkspaceRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateWorkspaceRequest
	GetResourceGroupId() *string
}

type CreateWorkspaceRequest struct {
	// The request body for creating a workspace.
	Body *CreateWorkspaceRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The client idempotency token.
	//
	// example:
	//
	// workspace-create-20260805-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The ID of the region where the workspace is located.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// Specifies the resource group to which the workspace belongs when it is created. If this parameter is omitted, the default resource group of the account is used.
	//
	// example:
	//
	// rg-acfm1234567890
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
}

func (s CreateWorkspaceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceRequest) GetBody() *CreateWorkspaceRequestBody {
	return s.Body
}

func (s *CreateWorkspaceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWorkspaceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateWorkspaceRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateWorkspaceRequest) SetBody(v *CreateWorkspaceRequestBody) *CreateWorkspaceRequest {
	s.Body = v
	return s
}

func (s *CreateWorkspaceRequest) SetClientToken(v string) *CreateWorkspaceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWorkspaceRequest) SetRegionId(v string) *CreateWorkspaceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateWorkspaceRequest) SetResourceGroupId(v string) *CreateWorkspaceRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateWorkspaceRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceRequestBody struct {
	// The name of the existing AgentSpace of the user. If this parameter is specified, the workspace is directly bound to the AgentSpace without creating a new one. The CloudMonitor workspace to which the AgentSpace belongs is subject to the server-side reverse lookup result, and the CmsWorkspace parameter does not need to be verified. When the workspace is deleted, it is only unbound, and the AgentSpace is not deleted. The AgentSpace must match the current account and region, and the associated CloudMonitor workspace must be obtained through reverse lookup. Otherwise, InvalidParameter is returned.
	//
	// example:
	//
	// my-agent-space
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The name of the existing CloudMonitor workspace of the user. If this parameter is specified, the workspace is bound to the CloudMonitor workspace, and the platform does not create a new one. When the workspace is deleted, it is only unbound, and the CloudMonitor workspace is not deleted. The CloudMonitor workspace must match the current account and region. Otherwise, InvalidParameter is returned.
	//
	// example:
	//
	// my-cms-workspace
	CmsWorkspace *string `json:"cmsWorkspace,omitempty" xml:"cmsWorkspace,omitempty"`
	// The name of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// production-agents
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network configuration of the workspace.
	NetworkConfiguration *CreateWorkspaceRequestBodyNetworkConfiguration `json:"networkConfiguration,omitempty" xml:"networkConfiguration,omitempty" type:"Struct"`
	// The optional JSON string of the workspace skill security scan policy. If this parameter is omitted, the existing compatibility behavior is maintained.
	//
	// example:
	//
	// {"enabled":false,"minBlockRiskLevel":"medium","maxSkipRatio":0.8}
	ScanPolicy *string `json:"scanPolicy,omitempty" xml:"scanPolicy,omitempty"`
	// The storage type of the workspace. PLATFORM indicates platform-managed storage, and PRIVATE indicates user-owned private Object Storage Service (OSS) storage.
	//
	// example:
	//
	// PRIVATE
	StorageType *string `json:"storageType,omitempty" xml:"storageType,omitempty"`
}

func (s CreateWorkspaceRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceRequestBody) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceRequestBody) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *CreateWorkspaceRequestBody) GetCmsWorkspace() *string {
	return s.CmsWorkspace
}

func (s *CreateWorkspaceRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateWorkspaceRequestBody) GetNetworkConfiguration() *CreateWorkspaceRequestBodyNetworkConfiguration {
	return s.NetworkConfiguration
}

func (s *CreateWorkspaceRequestBody) GetScanPolicy() *string {
	return s.ScanPolicy
}

func (s *CreateWorkspaceRequestBody) GetStorageType() *string {
	return s.StorageType
}

func (s *CreateWorkspaceRequestBody) SetAgentSpace(v string) *CreateWorkspaceRequestBody {
	s.AgentSpace = &v
	return s
}

func (s *CreateWorkspaceRequestBody) SetCmsWorkspace(v string) *CreateWorkspaceRequestBody {
	s.CmsWorkspace = &v
	return s
}

func (s *CreateWorkspaceRequestBody) SetName(v string) *CreateWorkspaceRequestBody {
	s.Name = &v
	return s
}

func (s *CreateWorkspaceRequestBody) SetNetworkConfiguration(v *CreateWorkspaceRequestBodyNetworkConfiguration) *CreateWorkspaceRequestBody {
	s.NetworkConfiguration = v
	return s
}

func (s *CreateWorkspaceRequestBody) SetScanPolicy(v string) *CreateWorkspaceRequestBody {
	s.ScanPolicy = &v
	return s
}

func (s *CreateWorkspaceRequestBody) SetStorageType(v string) *CreateWorkspaceRequestBody {
	s.StorageType = &v
	return s
}

func (s *CreateWorkspaceRequestBody) Validate() error {
	if s.NetworkConfiguration != nil {
		if err := s.NetworkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceRequestBodyNetworkConfiguration struct {
	// Specifies whether to enable private network ingress access. If this parameter is set to true, a VPC must be bound. If this parameter is not specified, the default value is false.
	//
	// example:
	//
	// true
	PrivateIngressEnabled *bool `json:"privateIngressEnabled,omitempty" xml:"privateIngressEnabled,omitempty"`
	// Specifies whether to allow public network egress access from the platform. If this parameter is not specified, the default value is true. This parameter only controls whether the latest versions of managed and custom agents use the public network egress of the platform. It does not control fixed historical versions, model or MCP proxy egress, or the public network egress of the user VPC.
	//
	// example:
	//
	// true
	PublicEgressEnabled *bool `json:"publicEgressEnabled,omitempty" xml:"publicEgressEnabled,omitempty"`
	// Specifies whether to allow public network ingress access. If this parameter is not specified, the default value is true. If this parameter is set to false, the public network entrances of all agent endpoints in the workspace are closed. If this parameter is set to true again, the original public network entrances are restored. INNER_DIRECT and user VPC entrances are not affected. Collaboration and Element Web entrances are not controlled by this parameter. If this parameter is set to false, the workspace VPC must be enabled.
	//
	// example:
	//
	// true
	PublicIngressEnabled *bool `json:"publicIngressEnabled,omitempty" xml:"publicIngressEnabled,omitempty"`
	// The VPC network configuration of the user.
	Vpc *CreateWorkspaceRequestBodyNetworkConfigurationVpc `json:"vpc,omitempty" xml:"vpc,omitempty" type:"Struct"`
}

func (s CreateWorkspaceRequestBodyNetworkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceRequestBodyNetworkConfiguration) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) GetPrivateIngressEnabled() *bool {
	return s.PrivateIngressEnabled
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) GetPublicEgressEnabled() *bool {
	return s.PublicEgressEnabled
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) GetPublicIngressEnabled() *bool {
	return s.PublicIngressEnabled
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) GetVpc() *CreateWorkspaceRequestBodyNetworkConfigurationVpc {
	return s.Vpc
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) SetPrivateIngressEnabled(v bool) *CreateWorkspaceRequestBodyNetworkConfiguration {
	s.PrivateIngressEnabled = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) SetPublicEgressEnabled(v bool) *CreateWorkspaceRequestBodyNetworkConfiguration {
	s.PublicEgressEnabled = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) SetPublicIngressEnabled(v bool) *CreateWorkspaceRequestBodyNetworkConfiguration {
	s.PublicIngressEnabled = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) SetVpc(v *CreateWorkspaceRequestBodyNetworkConfigurationVpc) *CreateWorkspaceRequestBodyNetworkConfiguration {
	s.Vpc = v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfiguration) Validate() error {
	if s.Vpc != nil {
		if err := s.Vpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceRequestBodyNetworkConfigurationVpc struct {
	// The ID of the security group bound to the egress direction of the user VPC. If this parameter is omitted, the platform creates an exclusive common egress security group for the workspace in the VPC. If this parameter is specified, the system verifies that the security group exists and matches the tenant, region, and VPC of the workspace. Otherwise, InvalidParameter is returned. The ingress and egress directions are independent of each other, and the same security group ID can be specified for both directions.
	//
	// example:
	//
	// sg-bp1234567890
	EgressSecurityGroupId *string `json:"egressSecurityGroupId,omitempty" xml:"egressSecurityGroupId,omitempty"`
	// Specifies whether to enable the VPC network.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The ID of the security group bound to the ingress direction of the user VPC. If this parameter is omitted, the platform creates an exclusive common ingress security group for the workspace, which is bound to the dedicated endpoint of the workspace when the VPC ingress is enabled. If this parameter is specified, the system verifies that the security group exists and matches the tenant, region, and VPC of the workspace. Otherwise, InvalidParameter is returned. If the workspace is bound to a VPC but the ingress is not enabled, you can save the ingress security group selection first, and the endpoint is allocated when the ingress is enabled. The ingress and egress directions are independent of each other, and the same security group ID can be specified for both directions.
	//
	// example:
	//
	// sg-bp1234567890
	IngressSecurityGroupId *string `json:"ingressSecurityGroupId,omitempty" xml:"ingressSecurityGroupId,omitempty"`
	// The list of vSwitch IDs. When the VPC network is enabled, the list must contain at least one vSwitch, and all vSwitches must belong to the VPC specified by VpcId.
	VSwitchIds []*string `json:"vSwitchIds,omitempty" xml:"vSwitchIds,omitempty" type:"Repeated"`
	// The ID of the user VPC.
	//
	// example:
	//
	// vpc-bp1234567890
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s CreateWorkspaceRequestBodyNetworkConfigurationVpc) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceRequestBodyNetworkConfigurationVpc) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) GetEgressSecurityGroupId() *string {
	return s.EgressSecurityGroupId
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) GetIngressSecurityGroupId() *string {
	return s.IngressSecurityGroupId
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) SetEgressSecurityGroupId(v string) *CreateWorkspaceRequestBodyNetworkConfigurationVpc {
	s.EgressSecurityGroupId = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) SetEnabled(v bool) *CreateWorkspaceRequestBodyNetworkConfigurationVpc {
	s.Enabled = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) SetIngressSecurityGroupId(v string) *CreateWorkspaceRequestBodyNetworkConfigurationVpc {
	s.IngressSecurityGroupId = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) SetVSwitchIds(v []*string) *CreateWorkspaceRequestBodyNetworkConfigurationVpc {
	s.VSwitchIds = v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) SetVpcId(v string) *CreateWorkspaceRequestBodyNetworkConfigurationVpc {
	s.VpcId = &v
	return s
}

func (s *CreateWorkspaceRequestBodyNetworkConfigurationVpc) Validate() error {
	return dara.Validate(s)
}
