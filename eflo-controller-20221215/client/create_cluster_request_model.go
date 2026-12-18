// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterDescription(v string) *CreateClusterRequest
	GetClusterDescription() *string
	SetClusterName(v string) *CreateClusterRequest
	GetClusterName() *string
	SetClusterType(v string) *CreateClusterRequest
	GetClusterType() *string
	SetComponents(v []*CreateClusterRequestComponents) *CreateClusterRequest
	GetComponents() []*CreateClusterRequestComponents
	SetHpnZone(v string) *CreateClusterRequest
	GetHpnZone() *string
	SetIgnoreFailedNodeTasks(v bool) *CreateClusterRequest
	GetIgnoreFailedNodeTasks() *bool
	SetNetworks(v *CreateClusterRequestNetworks) *CreateClusterRequest
	GetNetworks() *CreateClusterRequestNetworks
	SetNimizVSwitches(v []*string) *CreateClusterRequest
	GetNimizVSwitches() []*string
	SetNodeGroups(v []*CreateClusterRequestNodeGroups) *CreateClusterRequest
	GetNodeGroups() []*CreateClusterRequestNodeGroups
	SetOpenEniJumboFrame(v bool) *CreateClusterRequest
	GetOpenEniJumboFrame() *bool
	SetResourceGroupId(v string) *CreateClusterRequest
	GetResourceGroupId() *string
	SetTag(v []*CreateClusterRequestTag) *CreateClusterRequest
	GetTag() []*CreateClusterRequestTag
}

type CreateClusterRequest struct {
	// The description of the cluster.
	//
	// example:
	//
	// Standard cluster test
	ClusterDescription *string `json:"ClusterDescription,omitempty" xml:"ClusterDescription,omitempty"`
	// The name of the cluster.
	//
	// example:
	//
	// Standard_Cluster
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The type of the cluster.
	//
	// example:
	//
	// Lite
	ClusterType *string `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	// The components, which are software instances.
	Components []*CreateClusterRequestComponents `json:"Components,omitempty" xml:"Components,omitempty" type:"Repeated"`
	// The cluster number.
	//
	// example:
	//
	// A1
	HpnZone *string `json:"HpnZone,omitempty" xml:"HpnZone,omitempty"`
	// Specifies whether to skip failed node tasks. Default value: false.
	//
	// example:
	//
	// False
	IgnoreFailedNodeTasks *bool `json:"IgnoreFailedNodeTasks,omitempty" xml:"IgnoreFailedNodeTasks,omitempty"`
	// The network information.
	Networks *CreateClusterRequestNetworks `json:"Networks,omitempty" xml:"Networks,omitempty" type:"Struct"`
	// The node vSwitches.
	NimizVSwitches []*string `json:"NimizVSwitches,omitempty" xml:"NimizVSwitches,omitempty" type:"Repeated"`
	// The list of node groups. This parameter is actually required. If it is not provided, the API returns InvalidParameter (NodeGroups field required).
	NodeGroups []*CreateClusterRequestNodeGroups `json:"NodeGroups,omitempty" xml:"NodeGroups,omitempty" type:"Repeated"`
	// Specifies whether the network interface supports jumbo frames.
	//
	// example:
	//
	// false
	OpenEniJumboFrame *bool `json:"OpenEniJumboFrame,omitempty" xml:"OpenEniJumboFrame,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-aek2xdkc6icwfha
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The resource tags.
	Tag []*CreateClusterRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequest) GoString() string {
	return s.String()
}

func (s *CreateClusterRequest) GetClusterDescription() *string {
	return s.ClusterDescription
}

func (s *CreateClusterRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *CreateClusterRequest) GetClusterType() *string {
	return s.ClusterType
}

func (s *CreateClusterRequest) GetComponents() []*CreateClusterRequestComponents {
	return s.Components
}

func (s *CreateClusterRequest) GetHpnZone() *string {
	return s.HpnZone
}

func (s *CreateClusterRequest) GetIgnoreFailedNodeTasks() *bool {
	return s.IgnoreFailedNodeTasks
}

func (s *CreateClusterRequest) GetNetworks() *CreateClusterRequestNetworks {
	return s.Networks
}

func (s *CreateClusterRequest) GetNimizVSwitches() []*string {
	return s.NimizVSwitches
}

func (s *CreateClusterRequest) GetNodeGroups() []*CreateClusterRequestNodeGroups {
	return s.NodeGroups
}

func (s *CreateClusterRequest) GetOpenEniJumboFrame() *bool {
	return s.OpenEniJumboFrame
}

func (s *CreateClusterRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateClusterRequest) GetTag() []*CreateClusterRequestTag {
	return s.Tag
}

func (s *CreateClusterRequest) SetClusterDescription(v string) *CreateClusterRequest {
	s.ClusterDescription = &v
	return s
}

func (s *CreateClusterRequest) SetClusterName(v string) *CreateClusterRequest {
	s.ClusterName = &v
	return s
}

func (s *CreateClusterRequest) SetClusterType(v string) *CreateClusterRequest {
	s.ClusterType = &v
	return s
}

func (s *CreateClusterRequest) SetComponents(v []*CreateClusterRequestComponents) *CreateClusterRequest {
	s.Components = v
	return s
}

func (s *CreateClusterRequest) SetHpnZone(v string) *CreateClusterRequest {
	s.HpnZone = &v
	return s
}

func (s *CreateClusterRequest) SetIgnoreFailedNodeTasks(v bool) *CreateClusterRequest {
	s.IgnoreFailedNodeTasks = &v
	return s
}

func (s *CreateClusterRequest) SetNetworks(v *CreateClusterRequestNetworks) *CreateClusterRequest {
	s.Networks = v
	return s
}

func (s *CreateClusterRequest) SetNimizVSwitches(v []*string) *CreateClusterRequest {
	s.NimizVSwitches = v
	return s
}

func (s *CreateClusterRequest) SetNodeGroups(v []*CreateClusterRequestNodeGroups) *CreateClusterRequest {
	s.NodeGroups = v
	return s
}

func (s *CreateClusterRequest) SetOpenEniJumboFrame(v bool) *CreateClusterRequest {
	s.OpenEniJumboFrame = &v
	return s
}

func (s *CreateClusterRequest) SetResourceGroupId(v string) *CreateClusterRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateClusterRequest) SetTag(v []*CreateClusterRequestTag) *CreateClusterRequest {
	s.Tag = v
	return s
}

func (s *CreateClusterRequest) Validate() error {
	if s.Components != nil {
		for _, item := range s.Components {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Networks != nil {
		if err := s.Networks.Validate(); err != nil {
			return err
		}
	}
	if s.NodeGroups != nil {
		for _, item := range s.NodeGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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

type CreateClusterRequestComponents struct {
	// The component configuration.
	ComponentConfig *CreateClusterRequestComponentsComponentConfig `json:"ComponentConfig,omitempty" xml:"ComponentConfig,omitempty" type:"Struct"`
	// The component type.
	//
	// example:
	//
	// ACKEdge
	ComponentType *string `json:"ComponentType,omitempty" xml:"ComponentType,omitempty"`
}

func (s CreateClusterRequestComponents) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestComponents) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestComponents) GetComponentConfig() *CreateClusterRequestComponentsComponentConfig {
	return s.ComponentConfig
}

func (s *CreateClusterRequestComponents) GetComponentType() *string {
	return s.ComponentType
}

func (s *CreateClusterRequestComponents) SetComponentConfig(v *CreateClusterRequestComponentsComponentConfig) *CreateClusterRequestComponents {
	s.ComponentConfig = v
	return s
}

func (s *CreateClusterRequestComponents) SetComponentType(v string) *CreateClusterRequestComponents {
	s.ComponentType = &v
	return s
}

func (s *CreateClusterRequestComponents) Validate() error {
	if s.ComponentConfig != nil {
		if err := s.ComponentConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateClusterRequestComponentsComponentConfig struct {
	// The basic parameters of the component.
	//
	// example:
	//
	// {
	//
	//       "EndpointPublicAccess": false,
	//
	//       "ContainerCidr": "10.4.0.0/24",
	//
	//       "KeyPair": "test",
	//
	//       "NodeCidrMask": "25",
	//
	//       "ResourceGroupId": "rg-axsadm3sdzsdvdsndstdisd",
	//
	//       "WorkerSystemDiskCategory": "da",
	//
	//       "WorkerSystemDiskSize": 40,
	//
	//       "DeletionProtection": false,
	//
	//       "KubeProxy": "iptables",
	//
	//       "Name": "da",
	//
	//       "LoadBalancerSpec": "slb.s1.small",
	//
	//       "Runtime": {
	//
	//             "Version": "19.03.15",
	//
	//             "Name": "docker"
	//
	//       },
	//
	//       "IsEnterpriseSecurityGroup": true,
	//
	//       "Vpcid": "192.168.23.0/24",
	//
	//       "NumOfNodes": 1,
	//
	//       "VswitchIds": [
	//
	//             "dad"
	//
	//       ],
	//
	//       "ServiceCidr": "10.0.0.0/16",
	//
	//       "SnatEntry": false,
	//
	//       "kubernetesVersion": "1.20.11-aliyunedge.1",
	//
	//       "WorkerInstanceTypes": [
	//
	//             "da"
	//
	//       ]
	//
	// }
	BasicArgs interface{} `json:"BasicArgs,omitempty" xml:"BasicArgs,omitempty"`
	// The node pool configuration, which is used to establish the mapping between node groups and node pools. This parameter is required when ComponentType is set to ACKEdge. Leave this parameter empty for other component types.
	NodeUnits []interface{} `json:"NodeUnits,omitempty" xml:"NodeUnits,omitempty" type:"Repeated"`
}

func (s CreateClusterRequestComponentsComponentConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestComponentsComponentConfig) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestComponentsComponentConfig) GetBasicArgs() interface{} {
	return s.BasicArgs
}

func (s *CreateClusterRequestComponentsComponentConfig) GetNodeUnits() []interface{} {
	return s.NodeUnits
}

func (s *CreateClusterRequestComponentsComponentConfig) SetBasicArgs(v interface{}) *CreateClusterRequestComponentsComponentConfig {
	s.BasicArgs = v
	return s
}

func (s *CreateClusterRequestComponentsComponentConfig) SetNodeUnits(v []interface{}) *CreateClusterRequestComponentsComponentConfig {
	s.NodeUnits = v
	return s
}

func (s *CreateClusterRequestComponentsComponentConfig) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNetworks struct {
	// The IP address allocation policy.
	IpAllocationPolicy []*CreateClusterRequestNetworksIpAllocationPolicy `json:"IpAllocationPolicy,omitempty" xml:"IpAllocationPolicy,omitempty" type:"Repeated"`
	// The VPD configuration information.
	NewVpdInfo *CreateClusterRequestNetworksNewVpdInfo `json:"NewVpdInfo,omitempty" xml:"NewVpdInfo,omitempty" type:"Struct"`
	// The security group ID.
	//
	// example:
	//
	// sg-bp1d3dvbh9by7j5rujax
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The IP version.
	//
	// example:
	//
	// IPv4
	TailIpVersion *string `json:"TailIpVersion,omitempty" xml:"TailIpVersion,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-asjdfklj
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone ID of the vSwitch.
	//
	// example:
	//
	// cn-shanghai-b
	VSwitchZoneId *string `json:"VSwitchZoneId,omitempty" xml:"VSwitchZoneId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-0jl36lqzmc06qogy0t5ll
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The reused VPD information.
	VpdInfo *CreateClusterRequestNetworksVpdInfo `json:"VpdInfo,omitempty" xml:"VpdInfo,omitempty" type:"Struct"`
}

func (s CreateClusterRequestNetworks) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworks) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworks) GetIpAllocationPolicy() []*CreateClusterRequestNetworksIpAllocationPolicy {
	return s.IpAllocationPolicy
}

func (s *CreateClusterRequestNetworks) GetNewVpdInfo() *CreateClusterRequestNetworksNewVpdInfo {
	return s.NewVpdInfo
}

func (s *CreateClusterRequestNetworks) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateClusterRequestNetworks) GetTailIpVersion() *string {
	return s.TailIpVersion
}

func (s *CreateClusterRequestNetworks) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateClusterRequestNetworks) GetVSwitchZoneId() *string {
	return s.VSwitchZoneId
}

func (s *CreateClusterRequestNetworks) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateClusterRequestNetworks) GetVpdInfo() *CreateClusterRequestNetworksVpdInfo {
	return s.VpdInfo
}

func (s *CreateClusterRequestNetworks) SetIpAllocationPolicy(v []*CreateClusterRequestNetworksIpAllocationPolicy) *CreateClusterRequestNetworks {
	s.IpAllocationPolicy = v
	return s
}

func (s *CreateClusterRequestNetworks) SetNewVpdInfo(v *CreateClusterRequestNetworksNewVpdInfo) *CreateClusterRequestNetworks {
	s.NewVpdInfo = v
	return s
}

func (s *CreateClusterRequestNetworks) SetSecurityGroupId(v string) *CreateClusterRequestNetworks {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateClusterRequestNetworks) SetTailIpVersion(v string) *CreateClusterRequestNetworks {
	s.TailIpVersion = &v
	return s
}

func (s *CreateClusterRequestNetworks) SetVSwitchId(v string) *CreateClusterRequestNetworks {
	s.VSwitchId = &v
	return s
}

func (s *CreateClusterRequestNetworks) SetVSwitchZoneId(v string) *CreateClusterRequestNetworks {
	s.VSwitchZoneId = &v
	return s
}

func (s *CreateClusterRequestNetworks) SetVpcId(v string) *CreateClusterRequestNetworks {
	s.VpcId = &v
	return s
}

func (s *CreateClusterRequestNetworks) SetVpdInfo(v *CreateClusterRequestNetworksVpdInfo) *CreateClusterRequestNetworks {
	s.VpdInfo = v
	return s
}

func (s *CreateClusterRequestNetworks) Validate() error {
	if s.IpAllocationPolicy != nil {
		for _, item := range s.IpAllocationPolicy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NewVpdInfo != nil {
		if err := s.NewVpdInfo.Validate(); err != nil {
			return err
		}
	}
	if s.VpdInfo != nil {
		if err := s.VpdInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateClusterRequestNetworksIpAllocationPolicy struct {
	// The bond policy.
	BondPolicy *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy `json:"BondPolicy,omitempty" xml:"BondPolicy,omitempty" type:"Struct"`
	// The machine type allocation policy.
	MachineTypePolicy []*CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy `json:"MachineTypePolicy,omitempty" xml:"MachineTypePolicy,omitempty" type:"Repeated"`
	// The node allocation policy.
	NodePolicy []*CreateClusterRequestNetworksIpAllocationPolicyNodePolicy `json:"NodePolicy,omitempty" xml:"NodePolicy,omitempty" type:"Repeated"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicy) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) GetBondPolicy() *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy {
	return s.BondPolicy
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) GetMachineTypePolicy() []*CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy {
	return s.MachineTypePolicy
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) GetNodePolicy() []*CreateClusterRequestNetworksIpAllocationPolicyNodePolicy {
	return s.NodePolicy
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) SetBondPolicy(v *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) *CreateClusterRequestNetworksIpAllocationPolicy {
	s.BondPolicy = v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) SetMachineTypePolicy(v []*CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) *CreateClusterRequestNetworksIpAllocationPolicy {
	s.MachineTypePolicy = v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) SetNodePolicy(v []*CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) *CreateClusterRequestNetworksIpAllocationPolicy {
	s.NodePolicy = v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicy) Validate() error {
	if s.BondPolicy != nil {
		if err := s.BondPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.MachineTypePolicy != nil {
		for _, item := range s.MachineTypePolicy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NodePolicy != nil {
		for _, item := range s.NodePolicy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateClusterRequestNetworksIpAllocationPolicyBondPolicy struct {
	// The default cluster subnet for the bond.
	//
	// example:
	//
	// 172.168.0.0/24
	BondDefaultSubnet *string `json:"BondDefaultSubnet,omitempty" xml:"BondDefaultSubnet,omitempty"`
	// The bond information.
	Bonds []*CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds `json:"Bonds,omitempty" xml:"Bonds,omitempty" type:"Repeated"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) GetBondDefaultSubnet() *string {
	return s.BondDefaultSubnet
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) GetBonds() []*CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds {
	return s.Bonds
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) SetBondDefaultSubnet(v string) *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy {
	s.BondDefaultSubnet = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) SetBonds(v []*CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy {
	s.Bonds = v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicy) Validate() error {
	if s.Bonds != nil {
		for _, item := range s.Bonds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds struct {
	// The bond name.
	//
	// example:
	//
	// bond0
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The cluster subnet from which IP addresses are allocated.
	//
	// example:
	//
	// 172.16.0.0/24
	Subnet *string `json:"Subnet,omitempty" xml:"Subnet,omitempty"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) GetName() *string {
	return s.Name
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) GetSubnet() *string {
	return s.Subnet
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) SetName(v string) *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds {
	s.Name = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) SetSubnet(v string) *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds {
	s.Subnet = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyBondPolicyBonds) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy struct {
	// The bond information.
	Bonds []*CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds `json:"Bonds,omitempty" xml:"Bonds,omitempty" type:"Repeated"`
	// The machine type.
	//
	// example:
	//
	// efg1.nvga8n
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) GetBonds() []*CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds {
	return s.Bonds
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) GetMachineType() *string {
	return s.MachineType
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) SetBonds(v []*CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy {
	s.Bonds = v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) SetMachineType(v string) *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy {
	s.MachineType = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicy) Validate() error {
	if s.Bonds != nil {
		for _, item := range s.Bonds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds struct {
	// The bond name.
	//
	// example:
	//
	// bond0
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The cluster subnet from which IP addresses are allocated.
	//
	// example:
	//
	// 192.168.1.0/24
	Subnet *string `json:"Subnet,omitempty" xml:"Subnet,omitempty"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) GetName() *string {
	return s.Name
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) GetSubnet() *string {
	return s.Subnet
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) SetName(v string) *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds {
	s.Name = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) SetSubnet(v string) *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds {
	s.Subnet = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyMachineTypePolicyBonds) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNetworksIpAllocationPolicyNodePolicy struct {
	// The bond information.
	Bonds []*CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds `json:"Bonds,omitempty" xml:"Bonds,omitempty" type:"Repeated"`
	// The node ID.
	//
	// example:
	//
	// e01-cn-2r42vq62001
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) GetBonds() []*CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds {
	return s.Bonds
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) GetNodeId() *string {
	return s.NodeId
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) SetBonds(v []*CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy {
	s.Bonds = v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) SetNodeId(v string) *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy {
	s.NodeId = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicy) Validate() error {
	if s.Bonds != nil {
		for _, item := range s.Bonds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds struct {
	// The bond name.
	//
	// example:
	//
	// bond0
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The cluster subnet from which IP addresses are allocated.
	//
	// example:
	//
	// 10.0.0.0/24
	Subnet *string `json:"Subnet,omitempty" xml:"Subnet,omitempty"`
}

func (s CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) GetName() *string {
	return s.Name
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) GetSubnet() *string {
	return s.Subnet
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) SetName(v string) *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds {
	s.Name = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) SetSubnet(v string) *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds {
	s.Subnet = &v
	return s
}

func (s *CreateClusterRequestNetworksIpAllocationPolicyNodePolicyBonds) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNetworksNewVpdInfo struct {
	// The Cloud Enterprise Network (CEN) ID.
	//
	// example:
	//
	// cen-1gb1eftc5qp2ao75fo
	CenId *string `json:"CenId,omitempty" xml:"CenId,omitempty"`
	// The cloud link CIDR block.
	//
	// example:
	//
	// 172.16.0.0/24
	CloudLinkCidr *string `json:"CloudLinkCidr,omitempty" xml:"CloudLinkCidr,omitempty"`
	// The cloud link ID.
	//
	// example:
	//
	// vcc-cn-c4dtycm5i08
	CloudLinkId *string `json:"CloudLinkId,omitempty" xml:"CloudLinkId,omitempty"`
	// The virtual private cloud (VPC).
	//
	// example:
	//
	// vpc-0jl2x45apm6odc2c10h25
	MonitorVpcId *string `json:"MonitorVpcId,omitempty" xml:"MonitorVpcId,omitempty"`
	// The vSwitch.
	//
	// example:
	//
	// vsw-0jl2w3ffbghkss0x2foff
	MonitorVswitchId *string `json:"MonitorVswitchId,omitempty" xml:"MonitorVswitchId,omitempty"`
	// The cluster CIDR block.
	//
	// example:
	//
	// 192.168.0.0/16
	VpdCidr *string `json:"VpdCidr,omitempty" xml:"VpdCidr,omitempty"`
	// The cluster subnets.
	VpdSubnets []*CreateClusterRequestNetworksNewVpdInfoVpdSubnets `json:"VpdSubnets,omitempty" xml:"VpdSubnets,omitempty" type:"Repeated"`
}

func (s CreateClusterRequestNetworksNewVpdInfo) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksNewVpdInfo) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetCenId() *string {
	return s.CenId
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetCloudLinkCidr() *string {
	return s.CloudLinkCidr
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetCloudLinkId() *string {
	return s.CloudLinkId
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetMonitorVpcId() *string {
	return s.MonitorVpcId
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetMonitorVswitchId() *string {
	return s.MonitorVswitchId
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetVpdCidr() *string {
	return s.VpdCidr
}

func (s *CreateClusterRequestNetworksNewVpdInfo) GetVpdSubnets() []*CreateClusterRequestNetworksNewVpdInfoVpdSubnets {
	return s.VpdSubnets
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetCenId(v string) *CreateClusterRequestNetworksNewVpdInfo {
	s.CenId = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetCloudLinkCidr(v string) *CreateClusterRequestNetworksNewVpdInfo {
	s.CloudLinkCidr = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetCloudLinkId(v string) *CreateClusterRequestNetworksNewVpdInfo {
	s.CloudLinkId = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetMonitorVpcId(v string) *CreateClusterRequestNetworksNewVpdInfo {
	s.MonitorVpcId = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetMonitorVswitchId(v string) *CreateClusterRequestNetworksNewVpdInfo {
	s.MonitorVswitchId = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetVpdCidr(v string) *CreateClusterRequestNetworksNewVpdInfo {
	s.VpdCidr = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) SetVpdSubnets(v []*CreateClusterRequestNetworksNewVpdInfoVpdSubnets) *CreateClusterRequestNetworksNewVpdInfo {
	s.VpdSubnets = v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfo) Validate() error {
	if s.VpdSubnets != nil {
		for _, item := range s.VpdSubnets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateClusterRequestNetworksNewVpdInfoVpdSubnets struct {
	// The subnet CIDR block.
	//
	// example:
	//
	// 10.0.1.8/24
	SubnetCidr *string `json:"SubnetCidr,omitempty" xml:"SubnetCidr,omitempty"`
	// The subnet type.
	//
	// example:
	//
	// 10.0.2.8/24
	SubnetType *string `json:"SubnetType,omitempty" xml:"SubnetType,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-wulanchabu-b
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateClusterRequestNetworksNewVpdInfoVpdSubnets) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksNewVpdInfoVpdSubnets) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) GetSubnetCidr() *string {
	return s.SubnetCidr
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) GetSubnetType() *string {
	return s.SubnetType
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) SetSubnetCidr(v string) *CreateClusterRequestNetworksNewVpdInfoVpdSubnets {
	s.SubnetCidr = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) SetSubnetType(v string) *CreateClusterRequestNetworksNewVpdInfoVpdSubnets {
	s.SubnetType = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) SetZoneId(v string) *CreateClusterRequestNetworksNewVpdInfoVpdSubnets {
	s.ZoneId = &v
	return s
}

func (s *CreateClusterRequestNetworksNewVpdInfoVpdSubnets) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNetworksVpdInfo struct {
	// The VPC ID.
	//
	// example:
	//
	// vpd-vfuz6ejv
	VpdId *string `json:"VpdId,omitempty" xml:"VpdId,omitempty"`
	// The list of cluster subnet IDs. This parameter is required when you use VpdInfo to reuse an existing VPD. If you provide only VpdId and omit this parameter, the API returns InvalidParameter.
	VpdSubnets []*string `json:"VpdSubnets,omitempty" xml:"VpdSubnets,omitempty" type:"Repeated"`
}

func (s CreateClusterRequestNetworksVpdInfo) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNetworksVpdInfo) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNetworksVpdInfo) GetVpdId() *string {
	return s.VpdId
}

func (s *CreateClusterRequestNetworksVpdInfo) GetVpdSubnets() []*string {
	return s.VpdSubnets
}

func (s *CreateClusterRequestNetworksVpdInfo) SetVpdId(v string) *CreateClusterRequestNetworksVpdInfo {
	s.VpdId = &v
	return s
}

func (s *CreateClusterRequestNetworksVpdInfo) SetVpdSubnets(v []*string) *CreateClusterRequestNetworksVpdInfo {
	s.VpdSubnets = v
	return s
}

func (s *CreateClusterRequestNetworksVpdInfo) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNodeGroups struct {
	// Specifies whether file system mounting is supported.
	//
	// example:
	//
	// false
	FileSystemMountEnabled *bool `json:"FileSystemMountEnabled,omitempty" xml:"FileSystemMountEnabled,omitempty"`
	// The list of hypernodes.
	HyperNodes []*CreateClusterRequestNodeGroupsHyperNodes `json:"HyperNodes,omitempty" xml:"HyperNodes,omitempty" type:"Repeated"`
	// The system image ID.
	//
	// example:
	//
	// i190297201634099844192
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The name of the key pair. You must specify at least one of LoginPassword and KeyPairName. If neither is specified, the API returns InvalidParameter.
	//
	// example:
	//
	// test-keypair
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// The logon password. You must specify at least one of LoginPassword and KeyPairName. If neither is specified, the API returns InvalidParameter.
	//
	// example:
	//
	// Password
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The machine type.
	//
	// example:
	//
	// efg1.nvga1
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The network interface parameters.
	NetworkInterface []*CreateClusterRequestNodeGroupsNetworkInterface `json:"NetworkInterface,omitempty" xml:"NetworkInterface,omitempty" type:"Repeated"`
	// The network property settings.
	NetworkOptions *CreateClusterRequestNodeGroupsNetworkOptions `json:"NetworkOptions,omitempty" xml:"NetworkOptions,omitempty" type:"Struct"`
	// The description of the node group.
	//
	// example:
	//
	// Default node group
	NodeGroupDescription *string `json:"NodeGroupDescription,omitempty" xml:"NodeGroupDescription,omitempty"`
	// The name of the node group.
	//
	// example:
	//
	// emr-default
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The list of nodes.
	Nodes []*CreateClusterRequestNodeGroupsNodes `json:"Nodes,omitempty" xml:"Nodes,omitempty" type:"Repeated"`
	// The name of the RAM role for the node. You can call the ListRoles API operation of RAM to query the RAM roles that you have created. The trusted entity of the specified role must be Lingjun AI Computing Service.
	//
	// Note: You cannot clear an existing role.
	//
	// example:
	//
	// xianwen-test-ram-role
	RamRoleName *string `json:"RamRoleName,omitempty" xml:"RamRoleName,omitempty"`
	// The system cloud disk information.
	SystemDisk *CreateClusterRequestNodeGroupsSystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
	// The custom executable shell script. The script must be encoded in Base64. The maximum size of the raw data is 16 KB.
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// Specifies whether to enable GPU virtualization splitting.
	//
	// example:
	//
	// false
	VirtualGpuEnabled *bool `json:"VirtualGpuEnabled,omitempty" xml:"VirtualGpuEnabled,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-i
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateClusterRequestNodeGroups) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroups) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroups) GetFileSystemMountEnabled() *bool {
	return s.FileSystemMountEnabled
}

func (s *CreateClusterRequestNodeGroups) GetHyperNodes() []*CreateClusterRequestNodeGroupsHyperNodes {
	return s.HyperNodes
}

func (s *CreateClusterRequestNodeGroups) GetImageId() *string {
	return s.ImageId
}

func (s *CreateClusterRequestNodeGroups) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *CreateClusterRequestNodeGroups) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *CreateClusterRequestNodeGroups) GetMachineType() *string {
	return s.MachineType
}

func (s *CreateClusterRequestNodeGroups) GetNetworkInterface() []*CreateClusterRequestNodeGroupsNetworkInterface {
	return s.NetworkInterface
}

func (s *CreateClusterRequestNodeGroups) GetNetworkOptions() *CreateClusterRequestNodeGroupsNetworkOptions {
	return s.NetworkOptions
}

func (s *CreateClusterRequestNodeGroups) GetNodeGroupDescription() *string {
	return s.NodeGroupDescription
}

func (s *CreateClusterRequestNodeGroups) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *CreateClusterRequestNodeGroups) GetNodes() []*CreateClusterRequestNodeGroupsNodes {
	return s.Nodes
}

func (s *CreateClusterRequestNodeGroups) GetRamRoleName() *string {
	return s.RamRoleName
}

func (s *CreateClusterRequestNodeGroups) GetSystemDisk() *CreateClusterRequestNodeGroupsSystemDisk {
	return s.SystemDisk
}

func (s *CreateClusterRequestNodeGroups) GetUserData() *string {
	return s.UserData
}

func (s *CreateClusterRequestNodeGroups) GetVirtualGpuEnabled() *bool {
	return s.VirtualGpuEnabled
}

func (s *CreateClusterRequestNodeGroups) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateClusterRequestNodeGroups) SetFileSystemMountEnabled(v bool) *CreateClusterRequestNodeGroups {
	s.FileSystemMountEnabled = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetHyperNodes(v []*CreateClusterRequestNodeGroupsHyperNodes) *CreateClusterRequestNodeGroups {
	s.HyperNodes = v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetImageId(v string) *CreateClusterRequestNodeGroups {
	s.ImageId = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetKeyPairName(v string) *CreateClusterRequestNodeGroups {
	s.KeyPairName = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetLoginPassword(v string) *CreateClusterRequestNodeGroups {
	s.LoginPassword = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetMachineType(v string) *CreateClusterRequestNodeGroups {
	s.MachineType = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetNetworkInterface(v []*CreateClusterRequestNodeGroupsNetworkInterface) *CreateClusterRequestNodeGroups {
	s.NetworkInterface = v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetNetworkOptions(v *CreateClusterRequestNodeGroupsNetworkOptions) *CreateClusterRequestNodeGroups {
	s.NetworkOptions = v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetNodeGroupDescription(v string) *CreateClusterRequestNodeGroups {
	s.NodeGroupDescription = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetNodeGroupName(v string) *CreateClusterRequestNodeGroups {
	s.NodeGroupName = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetNodes(v []*CreateClusterRequestNodeGroupsNodes) *CreateClusterRequestNodeGroups {
	s.Nodes = v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetRamRoleName(v string) *CreateClusterRequestNodeGroups {
	s.RamRoleName = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetSystemDisk(v *CreateClusterRequestNodeGroupsSystemDisk) *CreateClusterRequestNodeGroups {
	s.SystemDisk = v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetUserData(v string) *CreateClusterRequestNodeGroups {
	s.UserData = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetVirtualGpuEnabled(v bool) *CreateClusterRequestNodeGroups {
	s.VirtualGpuEnabled = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) SetZoneId(v string) *CreateClusterRequestNodeGroups {
	s.ZoneId = &v
	return s
}

func (s *CreateClusterRequestNodeGroups) Validate() error {
	if s.HyperNodes != nil {
		for _, item := range s.HyperNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NetworkInterface != nil {
		for _, item := range s.NetworkInterface {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.NetworkOptions != nil {
		if err := s.NetworkOptions.Validate(); err != nil {
			return err
		}
	}
	if s.Nodes != nil {
		for _, item := range s.Nodes {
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

type CreateClusterRequestNodeGroupsHyperNodes struct {
	// The list of data cloud disks.
	DataDisk []*CreateClusterRequestNodeGroupsHyperNodesDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
	// The hostname.
	//
	// example:
	//
	// q25b01265.cloud.ng152
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The hypernode ID.
	//
	// example:
	//
	// e01-dw72u2c23jk
	HyperNodeId *string `json:"HyperNodeId,omitempty" xml:"HyperNodeId,omitempty"`
	// The logon password.
	//
	// example:
	//
	// aaadddddfdsfdsfsdffd
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-bp1xn9iq3s3p8218c4qu4
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-uf689skpx56nk7yfw0jhy
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateClusterRequestNodeGroupsHyperNodes) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsHyperNodes) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) GetDataDisk() []*CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	return s.DataDisk
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) GetHostname() *string {
	return s.Hostname
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) GetHyperNodeId() *string {
	return s.HyperNodeId
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) SetDataDisk(v []*CreateClusterRequestNodeGroupsHyperNodesDataDisk) *CreateClusterRequestNodeGroupsHyperNodes {
	s.DataDisk = v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) SetHostname(v string) *CreateClusterRequestNodeGroupsHyperNodes {
	s.Hostname = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) SetHyperNodeId(v string) *CreateClusterRequestNodeGroupsHyperNodes {
	s.HyperNodeId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) SetLoginPassword(v string) *CreateClusterRequestNodeGroupsHyperNodes {
	s.LoginPassword = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) SetVSwitchId(v string) *CreateClusterRequestNodeGroupsHyperNodes {
	s.VSwitchId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) SetVpcId(v string) *CreateClusterRequestNodeGroupsHyperNodes {
	s.VpcId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodes) Validate() error {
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

type CreateClusterRequestNodeGroupsHyperNodesDataDisk struct {
	// Specifies whether to enable the burst feature (performance burst).
	//
	// example:
	//
	// true
	BurstingEnabled *bool `json:"BurstingEnabled,omitempty" xml:"BurstingEnabled,omitempty"`
	// The category of the cloud disk. Valid values:
	//
	//  - cloud_essd: ESSD.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to delete the data cloud disk when the node is unsubscribed.
	//
	// example:
	//
	// true
	DeleteWithNode *bool `json:"DeleteWithNode,omitempty" xml:"DeleteWithNode,omitempty"`
	// The device name of the data cloud disk. This parameter is only used in full image scenarios. You can use this parameter to set the device name of the data cloud disk to match the source data cloud disk in the full image, and modify the properties of the corresponding data cloud disk. For scale-out without a full image, Device is set by the system by default. When you use a full image for scale-out:
	//
	// - Regardless of whether the data cloud disk parameters are explicitly set, the system restores the data cloud disks from the source image for the user, and the content is consistent with the source image data cloud disks.
	//
	// - If data cloud disks are explicitly specified but the Device parameter is not set, additional empty data cloud disks are created. The quantity and properties are specified by the user data cloud disk parameters.
	//
	// - If the Device of the explicitly specified data cloud disk does not match the Device of the source image data cloud disk, additional empty data cloud disks are created. The quantity and properties are specified by the user data cloud disk parameters.
	//
	// - If multiple data cloud disks and their Devices are explicitly specified, but all Devices point to the device of a single data cloud disk in the source image, only one of the user-specified data cloud disks matches and overwrites the source image data cloud disk via the device. The other specified data cloud disks are silently discarded, and no additional empty data cloud disks are created.
	//
	// - If the Device of the explicitly specified data cloud disk matches the Device of the source image data cloud disk, no additional empty data cloud disks are created. The user-specified data cloud disks correspond one-to-one with the source image data cloud disks via the device. If the Size of the data cloud disk set by the user is less than the Size of the source image data cloud disk, the system returns HTTP status code 417 and the error message: Data disk Size can not be less than the image data disk snapshot size for Device \"/dev/xvdb\".
	//
	// - The number of data cloud disks explicitly mounted to the node plus the number of data cloud disks restored from the image: for common cloud disk groups, the total cannot exceed 16; if CPFS is enabled, the total cannot exceed 4.
	//
	// example:
	//
	// /dev/xvdb
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// Specifies whether to encrypt the data cloud disk. Valid values:
	//
	// - true: Encrypt the data cloud disk.
	//
	// - false: Do not encrypt the data cloud disk.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must specify the request parameter Encrypted=true for the cloud disk. This ensures that the created cloud disk uses the key of the shared party.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID corresponding to the data cloud disk.
	//
	// If Encrypted is set to true and KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from an unshared encrypted snapshot, the encryption key used by the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Block Storage is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 57e27f4a-f60f-4e8f-bbae-6c042e9a5ed6
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// When you create an ESSD as the data cloud disk, set the performance level of the cloud disk. Valid values:
	//
	// - PL0: The cloud disk can deliver up to 10,000 random read/write IOPS.
	//
	// - PL1: The cloud disk can deliver up to 50,000 random read/write IOPS.
	//
	// - PL2: The cloud disk can deliver up to 100,000 random read/write IOPS.
	//
	// - PL3: The cloud disk can deliver up to 1,000,000 random read/write IOPS.
	//
	// Default value: PL1.
	//
	// example:
	//
	// PL0
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The read/write IOPS of the provisioned performance for a single ESSD AutoPL cloud disk.
	//
	// example:
	//
	// 10000
	ProvisionedIops *int64 `json:"ProvisionedIops,omitempty" xml:"ProvisionedIops,omitempty"`
	// The size of the cloud disk. Unit: GiB.
	//
	// example:
	//
	// 180
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateClusterRequestNodeGroupsHyperNodesDataDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsHyperNodesDataDisk) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetBurstingEnabled() *bool {
	return s.BurstingEnabled
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetCategory() *string {
	return s.Category
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetDeleteWithNode() *bool {
	return s.DeleteWithNode
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetDevice() *string {
	return s.Device
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetProvisionedIops() *int64 {
	return s.ProvisionedIops
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetBurstingEnabled(v bool) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.BurstingEnabled = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetCategory(v string) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.Category = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetDeleteWithNode(v bool) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.DeleteWithNode = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetDevice(v string) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.Device = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetEncrypted(v bool) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.Encrypted = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetKMSKeyId(v string) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.KMSKeyId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetPerformanceLevel(v string) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetProvisionedIops(v int64) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.ProvisionedIops = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) SetSize(v int32) *CreateClusterRequestNodeGroupsHyperNodesDataDisk {
	s.Size = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsHyperNodesDataDisk) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNodeGroupsNetworkInterface struct {
	// The network interface traffic mode. Valid values:
	//
	// - Standard: Uses the TCP traffic mode (default).
	//
	// - HighPerformance: Enables the Elastic RDMA Interface (ERI) and uses the RDMA traffic mode.
	//
	// example:
	//
	// Standard
	NetworkInterfaceTrafficMode *string `json:"NetworkInterfaceTrafficMode,omitempty" xml:"NetworkInterfaceTrafficMode,omitempty"`
	// The type of elastic network interface (ENI). Valid values: Primary: primary network interface controller (NIC).
	//
	// example:
	//
	// Primary
	NetworkInterfaceType *string `json:"NetworkInterfaceType,omitempty" xml:"NetworkInterfaceType,omitempty"`
	// The number of queue pairs for the RDMA network interface at the node level. To attach multiple RDMA network interfaces to an instance, manually specify the QueuePairNumber for each network interface based on the maximum QueuePairNumber supported by the instance type and the planned number of network interfaces. Ensure that the total number of queue pairs across all network interfaces does not exceed the maximum value allowed for the instance type. Call DescribeNodeType to view the upper limit for the instance type. Note: This parameter takes effect only when NetworkInterfaceTrafficMode is set to HighPerformance. If this parameter is not specified, the primary network interface occupies the maximum number of queue pairs allowed for the instance type, which is 120.
	//
	// example:
	//
	// 120
	QueuePairNumber *int32 `json:"QueuePairNumber,omitempty" xml:"QueuePairNumber,omitempty"`
}

func (s CreateClusterRequestNodeGroupsNetworkInterface) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsNetworkInterface) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) GetNetworkInterfaceTrafficMode() *string {
	return s.NetworkInterfaceTrafficMode
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) GetNetworkInterfaceType() *string {
	return s.NetworkInterfaceType
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) GetQueuePairNumber() *int32 {
	return s.QueuePairNumber
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) SetNetworkInterfaceTrafficMode(v string) *CreateClusterRequestNodeGroupsNetworkInterface {
	s.NetworkInterfaceTrafficMode = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) SetNetworkInterfaceType(v string) *CreateClusterRequestNodeGroupsNetworkInterface {
	s.NetworkInterfaceType = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) SetQueuePairNumber(v int32) *CreateClusterRequestNodeGroupsNetworkInterface {
	s.QueuePairNumber = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNetworkInterface) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNodeGroupsNetworkOptions struct {
	// The group-level jumbo frame settings. When the instance type supports jumbo frames, you can choose to enable or disable them. Nodes are scaled out according to the group-level jumbo frame settings. If not set for the group, the cluster-level jumbo frame configuration is used for scale-out. When the instance type does not support jumbo frames, explicitly passing true or false is rejected and a 400 InvalidParameter error is returned. You can call ListMachineNetworkInfo to check whether the instance type supports jumbo frames.
	//
	// example:
	//
	// true
	EnableJumboFrame *bool `json:"EnableJumboFrame,omitempty" xml:"EnableJumboFrame,omitempty"`
}

func (s CreateClusterRequestNodeGroupsNetworkOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsNetworkOptions) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsNetworkOptions) GetEnableJumboFrame() *bool {
	return s.EnableJumboFrame
}

func (s *CreateClusterRequestNodeGroupsNetworkOptions) SetEnableJumboFrame(v bool) *CreateClusterRequestNodeGroupsNetworkOptions {
	s.EnableJumboFrame = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNetworkOptions) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNodeGroupsNodes struct {
	// The data cloud disk specifications.
	DataDisk []*CreateClusterRequestNodeGroupsNodesDataDisk `json:"DataDisk,omitempty" xml:"DataDisk,omitempty" type:"Repeated"`
	// The hostname.
	//
	// example:
	//
	// 8d13b784-17a9-11ed-bc7b-acde48001122
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The logon password.
	//
	// example:
	//
	// Demo****123!
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The node ID.
	//
	// example:
	//
	// e01poc-cn-i7m2wnivf0d
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-bp169pi5fj151rrms4sia
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-0jlasms92fdxqd3wlf8ny
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateClusterRequestNodeGroupsNodes) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsNodes) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsNodes) GetDataDisk() []*CreateClusterRequestNodeGroupsNodesDataDisk {
	return s.DataDisk
}

func (s *CreateClusterRequestNodeGroupsNodes) GetHostname() *string {
	return s.Hostname
}

func (s *CreateClusterRequestNodeGroupsNodes) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *CreateClusterRequestNodeGroupsNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *CreateClusterRequestNodeGroupsNodes) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateClusterRequestNodeGroupsNodes) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateClusterRequestNodeGroupsNodes) SetDataDisk(v []*CreateClusterRequestNodeGroupsNodesDataDisk) *CreateClusterRequestNodeGroupsNodes {
	s.DataDisk = v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodes) SetHostname(v string) *CreateClusterRequestNodeGroupsNodes {
	s.Hostname = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodes) SetLoginPassword(v string) *CreateClusterRequestNodeGroupsNodes {
	s.LoginPassword = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodes) SetNodeId(v string) *CreateClusterRequestNodeGroupsNodes {
	s.NodeId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodes) SetVSwitchId(v string) *CreateClusterRequestNodeGroupsNodes {
	s.VSwitchId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodes) SetVpcId(v string) *CreateClusterRequestNodeGroupsNodes {
	s.VpcId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodes) Validate() error {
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

type CreateClusterRequestNodeGroupsNodesDataDisk struct {
	// Specifies whether to enable the burst feature (performance burst).
	//
	// example:
	//
	// false
	BurstingEnabled *bool `json:"BurstingEnabled,omitempty" xml:"BurstingEnabled,omitempty"`
	// The category of the data cloud disk.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to delete the data cloud disk when the node is unsubscribed.
	//
	// example:
	//
	// true
	DeleteWithNode *bool `json:"DeleteWithNode,omitempty" xml:"DeleteWithNode,omitempty"`
	// The device name of the data cloud disk. This parameter is only used in full image scenarios. You can use this parameter to set the device name of the data cloud disk to match the source data cloud disk in the full image, and modify the properties of the corresponding data cloud disk. For scale-out without a full image, Device is set by the system by default. When you use a full image for scale-out:
	//
	// - Regardless of whether the data cloud disk parameters are explicitly set, the system restores the data cloud disks from the source image for the user, and the content is consistent with the source image data cloud disks.
	//
	// - If data cloud disks are explicitly specified but the Device parameter is not set, additional empty data cloud disks are created. The quantity and properties are specified by the user data cloud disk parameters.
	//
	// - If the Device of the explicitly specified data cloud disk does not match the Device of the source image data cloud disk, additional empty data cloud disks are created. The quantity and properties are specified by the user data cloud disk parameters.
	//
	// - If multiple data cloud disks and their Devices are explicitly specified, but all Devices point to the device of a single data cloud disk in the source image, only one of the user-specified data cloud disks matches and overwrites the source image data cloud disk via the device. The other specified data cloud disks are silently discarded, and no additional empty data cloud disks are created.
	//
	// - If the Device of the explicitly specified data cloud disk matches the Device of the source image data cloud disk, no additional empty data cloud disks are created. The user-specified data cloud disks correspond one-to-one with the source image data cloud disks via the device. If the Size of the data cloud disk set by the user is less than the Size of the source image data cloud disk, the system returns HTTP status code 417 and the error message: Data disk Size can not be less than the image data disk snapshot size for Device \"/dev/xvdb\".
	//
	// - The number of data cloud disks explicitly mounted to the node plus the number of data cloud disks restored from the image: for common cloud disk groups, the total cannot exceed 16; if CPFS is enabled, the total cannot exceed 4.
	//
	// example:
	//
	// /dev/xvdb
	Device *string `json:"Device,omitempty" xml:"Device,omitempty"`
	// Specifies whether to encrypt the data cloud disk. Valid values:
	//
	// - true: Encrypt the data cloud disk.
	//
	// - false: Do not encrypt the data cloud disk.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must specify the request parameter Encrypted=true for the cloud disk. This ensures that the created cloud disk uses the key of the shared party.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID corresponding to the data cloud disk.
	//
	// If Encrypted is set to true and KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from an unshared encrypted snapshot, the encryption key used by the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Block Storage is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 3c0655ca-59c8-4878-ac02-e7fb93656504
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance metric of the data cloud disk.
	//
	// example:
	//
	// PL0
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The provisioned performance (IOPS). Valid values: 0 to 50000.
	//
	// example:
	//
	// 1000
	ProvisionedIops *int64 `json:"ProvisionedIops,omitempty" xml:"ProvisionedIops,omitempty"`
	// The size of the cloud disk.
	//
	// example:
	//
	// 10
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateClusterRequestNodeGroupsNodesDataDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsNodesDataDisk) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetBurstingEnabled() *bool {
	return s.BurstingEnabled
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetCategory() *string {
	return s.Category
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetDeleteWithNode() *bool {
	return s.DeleteWithNode
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetDevice() *string {
	return s.Device
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetProvisionedIops() *int64 {
	return s.ProvisionedIops
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) GetSize() *int32 {
	return s.Size
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetBurstingEnabled(v bool) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.BurstingEnabled = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetCategory(v string) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.Category = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetDeleteWithNode(v bool) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.DeleteWithNode = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetDevice(v string) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.Device = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetEncrypted(v bool) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.Encrypted = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetKMSKeyId(v string) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.KMSKeyId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetPerformanceLevel(v string) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetProvisionedIops(v int64) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.ProvisionedIops = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) SetSize(v int32) *CreateClusterRequestNodeGroupsNodesDataDisk {
	s.Size = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsNodesDataDisk) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestNodeGroupsSystemDisk struct {
	// The category of the cloud disk. Valid values:
	//
	//  - cloud_essd: ESSD.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to encrypt the system cloud disk. Valid values:
	//
	// - true: Encrypt the system cloud disk.
	//
	// - false: Do not encrypt the system cloud disk.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must specify the request parameter Encrypted=true for the cloud disk. This ensures that the created cloud disk uses the key of the shared party.
	//
	// > System cloud disk encryption during instance creation is not supported in Hong Kong (China) Zone D and Singapore Zone A.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID corresponding to the system cloud disk.
	//
	// If Encrypted is set to true and KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from an unshared encrypted snapshot, the encryption key used by the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Block Storage is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 3b424bd2-b120-4185-9665-84e9a312d91a
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// When you create an ESSD as the system cloud disk, set the performance level of the cloud disk. Valid values:
	//
	// - PL0: The cloud disk can deliver up to 10,000 random read/write IOPS.
	//
	// - PL1: The cloud disk can deliver up to 50,000 random read/write IOPS.
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the system cloud disk. Unit: GB.
	//
	// example:
	//
	// 9999
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateClusterRequestNodeGroupsSystemDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestNodeGroupsSystemDisk) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) GetCategory() *string {
	return s.Category
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) GetSize() *int32 {
	return s.Size
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) SetCategory(v string) *CreateClusterRequestNodeGroupsSystemDisk {
	s.Category = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) SetEncrypted(v bool) *CreateClusterRequestNodeGroupsSystemDisk {
	s.Encrypted = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) SetKMSKeyId(v string) *CreateClusterRequestNodeGroupsSystemDisk {
	s.KMSKeyId = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) SetPerformanceLevel(v string) *CreateClusterRequestNodeGroupsSystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) SetSize(v int32) *CreateClusterRequestNodeGroupsSystemDisk {
	s.Size = &v
	return s
}

func (s *CreateClusterRequestNodeGroupsSystemDisk) Validate() error {
	return dara.Validate(s)
}

type CreateClusterRequestTag struct {
	// The tag key.
	//
	// example:
	//
	// env-name
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// dev
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateClusterRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateClusterRequestTag) GoString() string {
	return s.String()
}

func (s *CreateClusterRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateClusterRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateClusterRequestTag) SetKey(v string) *CreateClusterRequestTag {
	s.Key = &v
	return s
}

func (s *CreateClusterRequestTag) SetValue(v string) *CreateClusterRequestTag {
	s.Value = &v
	return s
}

func (s *CreateClusterRequestTag) Validate() error {
	return dara.Validate(s)
}
