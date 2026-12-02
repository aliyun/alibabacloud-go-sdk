// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAttachInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCpuPolicy(v string) *AttachInstancesRequest
	GetCpuPolicy() *string
	SetFormatDisk(v bool) *AttachInstancesRequest
	GetFormatDisk() *bool
	SetFormatDiskOption(v string) *AttachInstancesRequest
	GetFormatDiskOption() *string
	SetImageId(v string) *AttachInstancesRequest
	GetImageId() *string
	SetInstances(v []*string) *AttachInstancesRequest
	GetInstances() []*string
	SetIsEdgeWorker(v bool) *AttachInstancesRequest
	GetIsEdgeWorker() *bool
	SetKeepInstanceName(v bool) *AttachInstancesRequest
	GetKeepInstanceName() *bool
	SetKeyPair(v string) *AttachInstancesRequest
	GetKeyPair() *string
	SetNodepoolId(v string) *AttachInstancesRequest
	GetNodepoolId() *string
	SetPassword(v string) *AttachInstancesRequest
	GetPassword() *string
	SetRdsInstances(v []*string) *AttachInstancesRequest
	GetRdsInstances() []*string
	SetRuntime(v *Runtime) *AttachInstancesRequest
	GetRuntime() *Runtime
	SetTags(v []*Tag) *AttachInstancesRequest
	GetTags() []*Tag
	SetUserData(v string) *AttachInstancesRequest
	GetUserData() *string
}

type AttachInstancesRequest struct {
	// The CPU management policy for the node. The following two policies are supported when the cluster version is 1.12.6 or later:
	//
	// - `static`: Allows you to enhance CPU affinity and exclusivity for pods with specific resource characteristics on the node.
	//
	// - `none`: Enables the existing default CPU affinity scheme.
	//
	// Default value: `none`.
	//
	// > This parameter is not supported if `nodepool_id` is specified.
	//
	// example:
	//
	// none
	CpuPolicy *string `json:"cpu_policy,omitempty" xml:"cpu_policy,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Use `format_disk_option` instead.
	//
	// - `true`: Equivalent to setting `format_disk_option` to `DataDisk`.
	//
	// - `false`: Equivalent to setting `format_disk_option` to `SystemDisk`.
	//
	// example:
	//
	// false
	FormatDisk *bool `json:"format_disk,omitempty" xml:"format_disk,omitempty"`
	// The disk formatting method. This parameter is mutually exclusive with `format_disk` set to `true`. Valid values:
	//
	// - `SystemDisk`: No additional initialization is performed. Container runtime data is stored on the system cloud disk or any disk that is already mounted to the relevant directory during import.
	//
	// - `DataDisk`: If a data cloud disk or local disk is mounted, the last disk is formatted and mounted to store container runtime data.
	//
	// - `NodePoolDiskConfig`: Initializes data cloud disks based on the configuration of the imported node pool. Cloud disks and elastic ephemeral disks are matched based on the `disk_name` field of the node pool and the `DiskName` field of the block storage. Local disks are matched sequentially based on the PCI address order. Node pool configurations that do not match any disk are ignored. You must specify `nodepool_id` when you use this option.
	//
	// 	Warning: The `DataDisk` option is retained only for historical compatibility and is strongly discouraged.
	//
	// This option uses the last disk in lexicographical order of device names under `/dev` (NVMe is preferred). Note that nvme9 takes precedence over nvme10. Operating systems with newer kernels such as Alinux 4 cannot guarantee a stable device order.
	//
	//
	// Disks with recognizable file systems during import skip the formatting step and are directly mounted.
	//
	// example:
	//
	// NodePoolDiskConfig
	FormatDiskOption *string `json:"format_disk_option,omitempty" xml:"format_disk_option,omitempty"`
	// The custom image ID.
	//
	// - If you specify a custom image ID, the system cloud disk image of the instance is replaced with the custom image.
	//
	// - If you do not specify this parameter, the default system image is used.
	//
	// > This parameter is not supported if `nodepool_id` is specified.
	//
	// example:
	//
	// aliyun_2_1903_x64_20G_alibase_20200529.vhd
	ImageId *string `json:"image_id,omitempty" xml:"image_id,omitempty"`
	// The list of ECS instances to be added.
	//
	// This parameter is required.
	Instances []*string `json:"instances,omitempty" xml:"instances,omitempty" type:"Repeated"`
	// Specifies whether the node to be added is an edge node, which is an ENS node. Valid values:
	//
	// - `true`: The node to be added is an edge node.
	//
	// - `false`: The node to be added is not an edge node.
	//
	// Default value: `false`.
	//
	// > If the node is an edge node, you must set this parameter to `true` to identify the node type as an ENS node.
	//
	// example:
	//
	// false
	IsEdgeWorker *bool `json:"is_edge_worker,omitempty" xml:"is_edge_worker,omitempty"`
	// Specifies whether to retain the original instance name. Valid values:
	//
	// - `true`: Retains the instance name.
	//
	// - `false`: Does not retain the instance name.
	//
	// Default value: `false`.
	//
	// example:
	//
	// false
	KeepInstanceName *bool `json:"keep_instance_name,omitempty" xml:"keep_instance_name,omitempty"`
	// The name of the key pair for the instances to be added. You can specify either the key_pair or password parameter, or leave both empty.
	//
	// > This parameter is not supported if `nodepool_id` is specified.
	//
	// example:
	//
	// security-key
	KeyPair *string `json:"key_pair,omitempty" xml:"key_pair,omitempty"`
	// The node pool ID. If you do not specify this parameter, the node is added to the default node pool.
	//
	// example:
	//
	// np615c0e0966124216a0412e10afe0****
	NodepoolId *string `json:"nodepool_id,omitempty" xml:"nodepool_id,omitempty"`
	// The SSH logon password for the instances to be added. You can specify either the key_pair or password parameter, or leave both empty.
	//
	// The password must meet the following requirements:
	//
	// - The password is 8 to 30 characters in length.
	//
	// - The password contains uppercase letters, lowercase letters, digits, and special characters.
	//
	// - The password does not contain backslashes (\) or double quotation marks (").
	//
	// For security purposes, the password is encrypted during transmission.
	//
	// example:
	//
	// Hello1234
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The list of RDS instances.
	RdsInstances []*string `json:"rds_instances,omitempty" xml:"rds_instances,omitempty" type:"Repeated"`
	// The container runtime.
	//
	// > This parameter is not supported if `nodepool_id` is specified.
	//
	// name: The name of the container runtime. ACK supports the following three container runtimes:
	//
	// - containerd: Recommended. Supported by all cluster versions.
	//
	// - Sandboxed-Container.runv: Sandboxed containers that provide higher isolation. Supported by clusters runtime version 1.24 and earlier.
	//
	// - docker: Supported by clusters runtime version 1.22 and earlier.
	//
	// Default value: containerd.
	//
	// version: The version of the container runtime. The default value is the latest version.
	//
	// For more information about the changes to the sandboxed container runtime, see [Sandboxed container runtime release notes](https://help.aliyun.com/document_detail/160312.html).
	Runtime *Runtime `json:"runtime,omitempty" xml:"runtime,omitempty"`
	// The node labels. Label definition rules:
	//
	// - A label is a case-sensitive key-value pair. You can configure up to 20 labels.
	//
	// - Label keys must be unique and can be up to 64 characters in length.
	//
	// - Label values can be empty and can be up to 128 characters in length.
	//
	// - Label keys and values cannot start with `aliyun`, `acs:`, `https://`, or `http://`.
	//
	// For more information, see [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/#syntax-and-character-set).
	//
	// > This parameter is not supported if `nodepool_id` is specified.
	Tags []*Tag `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The custom data for the node. For more information, see [Generate instance user data](https://help.aliyun.com/document_detail/49121.html).
	//
	// > This parameter is not supported if `nodepool_id` is specified.
	//
	// example:
	//
	// IyEvdXNyL2Jpbi9iYXNoCmVjaG8gIkhlbGxvIEFDSyEi
	UserData *string `json:"user_data,omitempty" xml:"user_data,omitempty"`
}

func (s AttachInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s AttachInstancesRequest) GoString() string {
	return s.String()
}

func (s *AttachInstancesRequest) GetCpuPolicy() *string {
	return s.CpuPolicy
}

func (s *AttachInstancesRequest) GetFormatDisk() *bool {
	return s.FormatDisk
}

func (s *AttachInstancesRequest) GetFormatDiskOption() *string {
	return s.FormatDiskOption
}

func (s *AttachInstancesRequest) GetImageId() *string {
	return s.ImageId
}

func (s *AttachInstancesRequest) GetInstances() []*string {
	return s.Instances
}

func (s *AttachInstancesRequest) GetIsEdgeWorker() *bool {
	return s.IsEdgeWorker
}

func (s *AttachInstancesRequest) GetKeepInstanceName() *bool {
	return s.KeepInstanceName
}

func (s *AttachInstancesRequest) GetKeyPair() *string {
	return s.KeyPair
}

func (s *AttachInstancesRequest) GetNodepoolId() *string {
	return s.NodepoolId
}

func (s *AttachInstancesRequest) GetPassword() *string {
	return s.Password
}

func (s *AttachInstancesRequest) GetRdsInstances() []*string {
	return s.RdsInstances
}

func (s *AttachInstancesRequest) GetRuntime() *Runtime {
	return s.Runtime
}

func (s *AttachInstancesRequest) GetTags() []*Tag {
	return s.Tags
}

func (s *AttachInstancesRequest) GetUserData() *string {
	return s.UserData
}

func (s *AttachInstancesRequest) SetCpuPolicy(v string) *AttachInstancesRequest {
	s.CpuPolicy = &v
	return s
}

func (s *AttachInstancesRequest) SetFormatDisk(v bool) *AttachInstancesRequest {
	s.FormatDisk = &v
	return s
}

func (s *AttachInstancesRequest) SetFormatDiskOption(v string) *AttachInstancesRequest {
	s.FormatDiskOption = &v
	return s
}

func (s *AttachInstancesRequest) SetImageId(v string) *AttachInstancesRequest {
	s.ImageId = &v
	return s
}

func (s *AttachInstancesRequest) SetInstances(v []*string) *AttachInstancesRequest {
	s.Instances = v
	return s
}

func (s *AttachInstancesRequest) SetIsEdgeWorker(v bool) *AttachInstancesRequest {
	s.IsEdgeWorker = &v
	return s
}

func (s *AttachInstancesRequest) SetKeepInstanceName(v bool) *AttachInstancesRequest {
	s.KeepInstanceName = &v
	return s
}

func (s *AttachInstancesRequest) SetKeyPair(v string) *AttachInstancesRequest {
	s.KeyPair = &v
	return s
}

func (s *AttachInstancesRequest) SetNodepoolId(v string) *AttachInstancesRequest {
	s.NodepoolId = &v
	return s
}

func (s *AttachInstancesRequest) SetPassword(v string) *AttachInstancesRequest {
	s.Password = &v
	return s
}

func (s *AttachInstancesRequest) SetRdsInstances(v []*string) *AttachInstancesRequest {
	s.RdsInstances = v
	return s
}

func (s *AttachInstancesRequest) SetRuntime(v *Runtime) *AttachInstancesRequest {
	s.Runtime = v
	return s
}

func (s *AttachInstancesRequest) SetTags(v []*Tag) *AttachInstancesRequest {
	s.Tags = v
	return s
}

func (s *AttachInstancesRequest) SetUserData(v string) *AttachInstancesRequest {
	s.UserData = &v
	return s
}

func (s *AttachInstancesRequest) Validate() error {
	if s.Runtime != nil {
		if err := s.Runtime.Validate(); err != nil {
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
