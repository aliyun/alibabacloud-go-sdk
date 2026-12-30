// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAINodeNumber(v int32) *ModifyDBClusterRequest
	GetAINodeNumber() *int32
	SetAINodeSpec(v string) *ModifyDBClusterRequest
	GetAINodeSpec() *string
	SetComputeResource(v string) *ModifyDBClusterRequest
	GetComputeResource() *string
	SetDBClusterId(v string) *ModifyDBClusterRequest
	GetDBClusterId() *string
	SetEnableDefaultResourcePool(v bool) *ModifyDBClusterRequest
	GetEnableDefaultResourcePool() *bool
	SetProductForm(v string) *ModifyDBClusterRequest
	GetProductForm() *string
	SetProductVersion(v string) *ModifyDBClusterRequest
	GetProductVersion() *string
	SetRegionId(v string) *ModifyDBClusterRequest
	GetRegionId() *string
	SetReservedNodeCount(v int32) *ModifyDBClusterRequest
	GetReservedNodeCount() *int32
	SetReservedNodeSize(v string) *ModifyDBClusterRequest
	GetReservedNodeSize() *string
	SetRoutingControllerNodeCountPaid(v int32) *ModifyDBClusterRequest
	GetRoutingControllerNodeCountPaid() *int32
	SetRoutingControllerNodeSize(v string) *ModifyDBClusterRequest
	GetRoutingControllerNodeSize() *string
	SetStorageResource(v string) *ModifyDBClusterRequest
	GetStorageResource() *string
}

type ModifyDBClusterRequest struct {
	// The number of AI nodes.
	//
	// example:
	//
	// 3
	AINodeNumber *int32 `json:"AINodeNumber,omitempty" xml:"AINodeNumber,omitempty"`
	// The AI node specifications.
	//
	// example:
	//
	// ADB.MLPlus.4
	AINodeSpec *string `json:"AINodeSpec,omitempty" xml:"AINodeSpec,omitempty"`
	// The reserved computing resources. Valid values: 0 ACU to 4096 ACU. Step size: 16. 1 ACU is approximately equal to 1 core and 4 GB of memory.
	//
	// > Specify the unit when you set this parameter.
	//
	// example:
	//
	// 16ACU
	ComputeResource *string `json:"ComputeResource,omitempty" xml:"ComputeResource,omitempty"`
	// The ID of the Data Lakehouse Edition cluster.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/454250.html) operation to query the ID of the Data Lakehouse Edition cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1r053byu48p****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Specifies whether to allocate all reserved computing resources to the default resource group (user_default). Valid values:
	//
	// - true (default): Yes.
	//
	// - false: No.
	//
	// example:
	//
	// true
	EnableDefaultResourcePool *bool `json:"EnableDefaultResourcePool,omitempty" xml:"EnableDefaultResourcePool,omitempty"`
	// The product form. Valid values:
	//
	// - **IntegrationForm**: Integration form.
	//
	// - **LegacyForm**: Data Lakehouse Edition.
	//
	// example:
	//
	// LegacyForm
	ProductForm *string `json:"ProductForm,omitempty" xml:"ProductForm,omitempty"`
	// The target product edition. When you switch from LegacyForm to IntegrationForm Enterprise Edition in-place, set this parameter to enterprise_version, and specify ProductForm, ReservedNodeSize, and ReservedNodeCount at the same time.
	//
	// example:
	//
	// enterprise_version
	ProductVersion *string `json:"ProductVersion,omitempty" xml:"ProductVersion,omitempty"`
	// The region ID.
	//
	// > You can call the [DescribeRegions](https://help.aliyun.com/document_detail/454314.html) operation to query the region ID of the specified Data Lakehouse Edition cluster.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The number of reserved nodes.
	//
	// - For Enterprise Edition, the default value is 3, and the step size is 3.
	//
	// - For Basic Edition, the default value is 1.
	//
	// > This parameter is required only when ProductForm is set to IntegrationForm.
	//
	// example:
	//
	// 3
	ReservedNodeCount *int32 `json:"ReservedNodeCount,omitempty" xml:"ReservedNodeCount,omitempty"`
	// The node specifications for reserved storage resources. Valid values: 8 ACU, 12 ACU, and 16 ACU.
	//
	// > Specify the unit when you set this parameter. This parameter is required only when ProductForm is set to IntegrationForm.
	//
	// example:
	//
	// 8ACU
	ReservedNodeSize *string `json:"ReservedNodeSize,omitempty" xml:"ReservedNodeSize,omitempty"`
	// The total number of paid routing controller (RC) nodes after the specification change. Valid values: 0 to 128. The actual available quantity is subject to instance limits. You can set this parameter to 0 when applicable, and free nodes are calculated separately. You can omit this parameter if you do not want to change the quantity. When you migrate a Data Warehouse Edition cluster to Enterprise Edition, you must purchase at least one paid routing controller node and specify this parameter together with RoutingControllerNodeSize.
	//
	// example:
	//
	// 2
	RoutingControllerNodeCountPaid *int32 `json:"RoutingControllerNodeCountPaid,omitempty" xml:"RoutingControllerNodeCountPaid,omitempty"`
	// The target specification of a single routing controller (RC) node after the specification change, in ACUs. Pass a pure numeric string. For example, `4` indicates 4 ACUs. The available specifications are subject to the sales configurations in the region where the instance resides. You can omit this parameter if you do not want to change the specification. When you migrate a Data Warehouse Edition cluster to Enterprise Edition, you must specify this parameter together with RoutingControllerNodeCountPaid.
	//
	// example:
	//
	// 4
	RoutingControllerNodeSize *string `json:"RoutingControllerNodeSize,omitempty" xml:"RoutingControllerNodeSize,omitempty"`
	// The reserved storage resources. Valid values: 0 ACU to 2064 ACU. Step size: 24. 1 ACU is approximately equal to 1 core and 4 GB of memory.
	//
	// > Specify the unit when you set this parameter.
	//
	// example:
	//
	// 24ACU
	StorageResource *string `json:"StorageResource,omitempty" xml:"StorageResource,omitempty"`
}

func (s ModifyDBClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBClusterRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBClusterRequest) GetAINodeNumber() *int32 {
	return s.AINodeNumber
}

func (s *ModifyDBClusterRequest) GetAINodeSpec() *string {
	return s.AINodeSpec
}

func (s *ModifyDBClusterRequest) GetComputeResource() *string {
	return s.ComputeResource
}

func (s *ModifyDBClusterRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyDBClusterRequest) GetEnableDefaultResourcePool() *bool {
	return s.EnableDefaultResourcePool
}

func (s *ModifyDBClusterRequest) GetProductForm() *string {
	return s.ProductForm
}

func (s *ModifyDBClusterRequest) GetProductVersion() *string {
	return s.ProductVersion
}

func (s *ModifyDBClusterRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDBClusterRequest) GetReservedNodeCount() *int32 {
	return s.ReservedNodeCount
}

func (s *ModifyDBClusterRequest) GetReservedNodeSize() *string {
	return s.ReservedNodeSize
}

func (s *ModifyDBClusterRequest) GetRoutingControllerNodeCountPaid() *int32 {
	return s.RoutingControllerNodeCountPaid
}

func (s *ModifyDBClusterRequest) GetRoutingControllerNodeSize() *string {
	return s.RoutingControllerNodeSize
}

func (s *ModifyDBClusterRequest) GetStorageResource() *string {
	return s.StorageResource
}

func (s *ModifyDBClusterRequest) SetAINodeNumber(v int32) *ModifyDBClusterRequest {
	s.AINodeNumber = &v
	return s
}

func (s *ModifyDBClusterRequest) SetAINodeSpec(v string) *ModifyDBClusterRequest {
	s.AINodeSpec = &v
	return s
}

func (s *ModifyDBClusterRequest) SetComputeResource(v string) *ModifyDBClusterRequest {
	s.ComputeResource = &v
	return s
}

func (s *ModifyDBClusterRequest) SetDBClusterId(v string) *ModifyDBClusterRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyDBClusterRequest) SetEnableDefaultResourcePool(v bool) *ModifyDBClusterRequest {
	s.EnableDefaultResourcePool = &v
	return s
}

func (s *ModifyDBClusterRequest) SetProductForm(v string) *ModifyDBClusterRequest {
	s.ProductForm = &v
	return s
}

func (s *ModifyDBClusterRequest) SetProductVersion(v string) *ModifyDBClusterRequest {
	s.ProductVersion = &v
	return s
}

func (s *ModifyDBClusterRequest) SetRegionId(v string) *ModifyDBClusterRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDBClusterRequest) SetReservedNodeCount(v int32) *ModifyDBClusterRequest {
	s.ReservedNodeCount = &v
	return s
}

func (s *ModifyDBClusterRequest) SetReservedNodeSize(v string) *ModifyDBClusterRequest {
	s.ReservedNodeSize = &v
	return s
}

func (s *ModifyDBClusterRequest) SetRoutingControllerNodeCountPaid(v int32) *ModifyDBClusterRequest {
	s.RoutingControllerNodeCountPaid = &v
	return s
}

func (s *ModifyDBClusterRequest) SetRoutingControllerNodeSize(v string) *ModifyDBClusterRequest {
	s.RoutingControllerNodeSize = &v
	return s
}

func (s *ModifyDBClusterRequest) SetStorageResource(v string) *ModifyDBClusterRequest {
	s.StorageResource = &v
	return s
}

func (s *ModifyDBClusterRequest) Validate() error {
	return dara.Validate(s)
}
