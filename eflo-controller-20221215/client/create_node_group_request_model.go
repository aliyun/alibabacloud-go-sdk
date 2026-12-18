// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNodeGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *CreateNodeGroupRequest
	GetClusterId() *string
	SetNodeGroup(v *CreateNodeGroupRequestNodeGroup) *CreateNodeGroupRequest
	GetNodeGroup() *CreateNodeGroupRequestNodeGroup
	SetNodeUnit(v map[string]interface{}) *CreateNodeGroupRequest
	GetNodeUnit() map[string]interface{}
}

type CreateNodeGroupRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i118191731740041623425
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The node ID.
	//
	// This parameter is required.
	NodeGroup *CreateNodeGroupRequestNodeGroup `json:"NodeGroup,omitempty" xml:"NodeGroup,omitempty" type:"Struct"`
	// The node information.
	//
	// example:
	//
	// {"NodeUnitId":"3c2999a8-2b95-4409-93c5-ad3985fc5c9f","ResourceGroupId":"","MaxNodes":0,"NodeUnitName":"asi_cn-serverless-sale_e01-lingjun-psale"}
	NodeUnit map[string]interface{} `json:"NodeUnit,omitempty" xml:"NodeUnit,omitempty"`
}

func (s CreateNodeGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateNodeGroupRequest) GetNodeGroup() *CreateNodeGroupRequestNodeGroup {
	return s.NodeGroup
}

func (s *CreateNodeGroupRequest) GetNodeUnit() map[string]interface{} {
	return s.NodeUnit
}

func (s *CreateNodeGroupRequest) SetClusterId(v string) *CreateNodeGroupRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateNodeGroupRequest) SetNodeGroup(v *CreateNodeGroupRequestNodeGroup) *CreateNodeGroupRequest {
	s.NodeGroup = v
	return s
}

func (s *CreateNodeGroupRequest) SetNodeUnit(v map[string]interface{}) *CreateNodeGroupRequest {
	s.NodeUnit = v
	return s
}

func (s *CreateNodeGroupRequest) Validate() error {
	if s.NodeGroup != nil {
		if err := s.NodeGroup.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateNodeGroupRequestNodeGroup struct {
	// The zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-wulanchabu-b
	Az *string `json:"Az,omitempty" xml:"Az,omitempty"`
	// Specifies whether file system mounting is supported.
	//
	// example:
	//
	// false
	FileSystemMountEnabled *bool `json:"FileSystemMountEnabled,omitempty" xml:"FileSystemMountEnabled,omitempty"`
	// The image ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i191887641687336652616
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The name of the key pair. This parameter is optional. You can also set this parameter by calling UpdateNodeAttribute after the scale-out is complete. You must specify at least one of LoginPassword and KeyPairName. If neither is specified, the API returns InvalidParameter.
	//
	// example:
	//
	// test-keypair
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// The logon password. This parameter is optional. You can also set this parameter by calling UpdateNodeAttribute after the scale-out is complete. You must specify at least one of LoginPassword and KeyPairName. If neither is specified, the API returns InvalidParameter.
	//
	// example:
	//
	// test-LoginPassword
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The machine type.
	//
	// This parameter is required.
	//
	// example:
	//
	// mock-machine-type3
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The network interface parameters.
	NetworkInterface []*CreateNodeGroupRequestNodeGroupNetworkInterface `json:"NetworkInterface,omitempty" xml:"NetworkInterface,omitempty" type:"Repeated"`
	// The network attribute settings.
	NetworkOptions *CreateNodeGroupRequestNodeGroupNetworkOptions `json:"NetworkOptions,omitempty" xml:"NetworkOptions,omitempty" type:"Struct"`
	// The description of the node group.
	//
	// example:
	//
	// Node group description
	NodeGroupDescription *string `json:"NodeGroupDescription,omitempty" xml:"NodeGroupDescription,omitempty"`
	// The name of the node group.
	//
	// This parameter is required.
	//
	// example:
	//
	// PAI-LINGJUN
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The name of the Resource Access Management (RAM) role for the node. You can call the ListRoles API operation to query the RAM roles that you have created. The trusted entity of the role must be Lingjun AI Computing Service.
	//
	// Note: You cannot clear an existing role.
	//
	// example:
	//
	// xianwen-test-ram-role
	RamRoleName *string `json:"RamRoleName,omitempty" xml:"RamRoleName,omitempty"`
	// The system cloud disk configuration details.
	SystemDisk *CreateNodeGroupRequestNodeGroupSystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
	// The custom executable shell script. The script must be Base64-encoded. The maximum size of the raw data is 16 KB.
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// Specifies whether to enable GPU virtualization.
	//
	// example:
	//
	// false
	VirtualGpuEnabled *bool `json:"VirtualGpuEnabled,omitempty" xml:"VirtualGpuEnabled,omitempty"`
}

func (s CreateNodeGroupRequestNodeGroup) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequestNodeGroup) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequestNodeGroup) GetAz() *string {
	return s.Az
}

func (s *CreateNodeGroupRequestNodeGroup) GetFileSystemMountEnabled() *bool {
	return s.FileSystemMountEnabled
}

func (s *CreateNodeGroupRequestNodeGroup) GetImageId() *string {
	return s.ImageId
}

func (s *CreateNodeGroupRequestNodeGroup) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *CreateNodeGroupRequestNodeGroup) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *CreateNodeGroupRequestNodeGroup) GetMachineType() *string {
	return s.MachineType
}

func (s *CreateNodeGroupRequestNodeGroup) GetNetworkInterface() []*CreateNodeGroupRequestNodeGroupNetworkInterface {
	return s.NetworkInterface
}

func (s *CreateNodeGroupRequestNodeGroup) GetNetworkOptions() *CreateNodeGroupRequestNodeGroupNetworkOptions {
	return s.NetworkOptions
}

func (s *CreateNodeGroupRequestNodeGroup) GetNodeGroupDescription() *string {
	return s.NodeGroupDescription
}

func (s *CreateNodeGroupRequestNodeGroup) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *CreateNodeGroupRequestNodeGroup) GetRamRoleName() *string {
	return s.RamRoleName
}

func (s *CreateNodeGroupRequestNodeGroup) GetSystemDisk() *CreateNodeGroupRequestNodeGroupSystemDisk {
	return s.SystemDisk
}

func (s *CreateNodeGroupRequestNodeGroup) GetUserData() *string {
	return s.UserData
}

func (s *CreateNodeGroupRequestNodeGroup) GetVirtualGpuEnabled() *bool {
	return s.VirtualGpuEnabled
}

func (s *CreateNodeGroupRequestNodeGroup) SetAz(v string) *CreateNodeGroupRequestNodeGroup {
	s.Az = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetFileSystemMountEnabled(v bool) *CreateNodeGroupRequestNodeGroup {
	s.FileSystemMountEnabled = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetImageId(v string) *CreateNodeGroupRequestNodeGroup {
	s.ImageId = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetKeyPairName(v string) *CreateNodeGroupRequestNodeGroup {
	s.KeyPairName = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetLoginPassword(v string) *CreateNodeGroupRequestNodeGroup {
	s.LoginPassword = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetMachineType(v string) *CreateNodeGroupRequestNodeGroup {
	s.MachineType = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetNetworkInterface(v []*CreateNodeGroupRequestNodeGroupNetworkInterface) *CreateNodeGroupRequestNodeGroup {
	s.NetworkInterface = v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetNetworkOptions(v *CreateNodeGroupRequestNodeGroupNetworkOptions) *CreateNodeGroupRequestNodeGroup {
	s.NetworkOptions = v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetNodeGroupDescription(v string) *CreateNodeGroupRequestNodeGroup {
	s.NodeGroupDescription = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetNodeGroupName(v string) *CreateNodeGroupRequestNodeGroup {
	s.NodeGroupName = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetRamRoleName(v string) *CreateNodeGroupRequestNodeGroup {
	s.RamRoleName = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetSystemDisk(v *CreateNodeGroupRequestNodeGroupSystemDisk) *CreateNodeGroupRequestNodeGroup {
	s.SystemDisk = v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetUserData(v string) *CreateNodeGroupRequestNodeGroup {
	s.UserData = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetVirtualGpuEnabled(v bool) *CreateNodeGroupRequestNodeGroup {
	s.VirtualGpuEnabled = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) Validate() error {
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
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateNodeGroupRequestNodeGroupNetworkInterface struct {
	// The traffic mode of the network interface. Valid values:
	//
	// - Standard: Uses the TCP traffic mode. This is the default value.
	//
	// - HighPerformance: Enables the Elastic RDMA Interface (ERI) and uses the RDMA traffic mode.
	//
	// example:
	//
	// Standard
	NetworkInterfaceTrafficMode *string `json:"NetworkInterfaceTrafficMode,omitempty" xml:"NetworkInterfaceTrafficMode,omitempty"`
	// The type of elastic network interfaces (ENIs). Valid value:
	//
	// - Primary: Primary network interface controller (NIC).
	//
	// example:
	//
	// Primary
	NetworkInterfaceType *string `json:"NetworkInterfaceType,omitempty" xml:"NetworkInterfaceType,omitempty"`
	// The number of queue pairs for the RDMA network interface. If you want to attach multiple RDMA network interfaces to the instance, we recommend that you manually specify the QueuePairNumber for each network interface based on the maximum QueuePairNumber supported by the instance type and the planned number of network interfaces. Ensure that the total number of queue pairs for all network interfaces does not exceed the maximum value allowed for the instance type. You can call DescribeNodeType to view the upper limit of the instance type. Note: This parameter takes effect only when NetworkInterfaceTrafficMode is set to HighPerformance. If you do not specify this parameter, the primary network interface occupies the maximum number of queue pairs allowed for the instance type, which is 120.
	//
	// example:
	//
	// 80
	QueuePairNumber *int32 `json:"QueuePairNumber,omitempty" xml:"QueuePairNumber,omitempty"`
}

func (s CreateNodeGroupRequestNodeGroupNetworkInterface) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequestNodeGroupNetworkInterface) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) GetNetworkInterfaceTrafficMode() *string {
	return s.NetworkInterfaceTrafficMode
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) GetNetworkInterfaceType() *string {
	return s.NetworkInterfaceType
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) GetQueuePairNumber() *int32 {
	return s.QueuePairNumber
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) SetNetworkInterfaceTrafficMode(v string) *CreateNodeGroupRequestNodeGroupNetworkInterface {
	s.NetworkInterfaceTrafficMode = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) SetNetworkInterfaceType(v string) *CreateNodeGroupRequestNodeGroupNetworkInterface {
	s.NetworkInterfaceType = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) SetQueuePairNumber(v int32) *CreateNodeGroupRequestNodeGroupNetworkInterface {
	s.QueuePairNumber = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupNetworkInterface) Validate() error {
	return dara.Validate(s)
}

type CreateNodeGroupRequestNodeGroupNetworkOptions struct {
	// The jumbo frame setting at the node group level. If the machine type supports jumbo frames, you can choose to enable or disable them. Nodes are scaled out based on the group-level jumbo frame setting. If this setting is not configured for the group, the cluster-level jumbo frame configuration is used for scale-out. If the machine type does not support jumbo frames, explicitly passing true or false is rejected, and a 400 InvalidParameter error is returned. You can call ListMachineNetworkInfo to check whether the machine type supports jumbo frames.
	//
	// example:
	//
	// true
	EnableJumboFrame *bool `json:"EnableJumboFrame,omitempty" xml:"EnableJumboFrame,omitempty"`
}

func (s CreateNodeGroupRequestNodeGroupNetworkOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequestNodeGroupNetworkOptions) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequestNodeGroupNetworkOptions) GetEnableJumboFrame() *bool {
	return s.EnableJumboFrame
}

func (s *CreateNodeGroupRequestNodeGroupNetworkOptions) SetEnableJumboFrame(v bool) *CreateNodeGroupRequestNodeGroupNetworkOptions {
	s.EnableJumboFrame = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupNetworkOptions) Validate() error {
	return dara.Validate(s)
}

type CreateNodeGroupRequestNodeGroupSystemDisk struct {
	// The cloud disk type. Valid values:
	//
	// - cloud_essd: ESSD (which provides higher performance than standard SSD).
	//
	// example:
	//
	// clou_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to encrypt the system cloud disk. Valid values:
	//
	// - true: Encrypts the cloud disk.
	//
	// - false: Does not encrypt the cloud disk.
	//
	// Default value: false.
	//
	// 	Notice: When you create a cloud disk from an encrypted snapshot that is shared with you, you must set the Encrypted request parameter to true to ensure that the created cloud disk is encrypted by using your own key.</notice>
	//
	// > System cloud disk encryption during instance creation is not supported in Hong Kong (China) Zone D and Singapore Zone A (when the zone is active).
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID for the system cloud disk.
	//
	// If the Encrypted Settings are set to true but you do not specify KMSKeyId, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from an unshared encrypted snapshot, the encryption key used for the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Elastic Block Storage (EBS) is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 2ae0a815-a877-4bce-b5ec-4becb8ab4d89
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance level Settings of the ESSD (which provides higher performance than standard SSD) used as the system cloud disk. Valid values:
	//
	// - PL0: A single disk can deliver up to 10,000 random read/write IOPS.
	//
	// - PL1: A single disk can deliver up to 50,000 random read/write IOPS.
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the cloud disk. Unit: GB.
	//
	// example:
	//
	// 1000
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateNodeGroupRequestNodeGroupSystemDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequestNodeGroupSystemDisk) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetCategory() *string {
	return s.Category
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetSize() *int32 {
	return s.Size
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetCategory(v string) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.Category = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetEncrypted(v bool) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.Encrypted = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetKMSKeyId(v string) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.KMSKeyId = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetPerformanceLevel(v string) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetSize(v int32) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.Size = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) Validate() error {
	return dara.Validate(s)
}
