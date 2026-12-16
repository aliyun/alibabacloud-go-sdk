// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePrePayInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfluentConfig(v *CreatePrePayInstanceRequestConfluentConfig) *CreatePrePayInstanceRequest
	GetConfluentConfig() *CreatePrePayInstanceRequestConfluentConfig
	SetDeployType(v int32) *CreatePrePayInstanceRequest
	GetDeployType() *int32
	SetDiskSize(v int32) *CreatePrePayInstanceRequest
	GetDiskSize() *int32
	SetDiskType(v string) *CreatePrePayInstanceRequest
	GetDiskType() *string
	SetDuration(v int32) *CreatePrePayInstanceRequest
	GetDuration() *int32
	SetEipMax(v int32) *CreatePrePayInstanceRequest
	GetEipMax() *int32
	SetIoMaxSpec(v string) *CreatePrePayInstanceRequest
	GetIoMaxSpec() *string
	SetPaidType(v int32) *CreatePrePayInstanceRequest
	GetPaidType() *int32
	SetPartitionNum(v int32) *CreatePrePayInstanceRequest
	GetPartitionNum() *int32
	SetRegionId(v string) *CreatePrePayInstanceRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreatePrePayInstanceRequest
	GetResourceGroupId() *string
	SetSpecType(v string) *CreatePrePayInstanceRequest
	GetSpecType() *string
	SetTag(v []*CreatePrePayInstanceRequestTag) *CreatePrePayInstanceRequest
	GetTag() []*CreatePrePayInstanceRequestTag
}

type CreatePrePayInstanceRequest struct {
	// The configurations of Confluent components.
	//
	//
	// > This parameter is required when you create a Confluent instance.
	ConfluentConfig *CreatePrePayInstanceRequestConfluentConfig `json:"ConfluentConfig,omitempty" xml:"ConfluentConfig,omitempty" type:"Struct"`
	// The deployment type. Valid values:
	//
	// - **4**: Internet- and VPC-connected instance
	//
	// - **5**: VPC-connected instance
	//
	//
	// > If you create a Confluent instance, you cannot select the deployment type. You can only set this parameter to 5. After the purchase, you can configure whether to expose each component to the Internet.
	//
	// example:
	//
	// 5
	DeployType *int32 `json:"DeployType,omitempty" xml:"DeployType,omitempty"`
	// The disk capacity. Unit: GB.
	//
	// For the valid values, see [Billing](https://help.aliyun.com/document_detail/84737.html).
	//
	// > If you create a Confluent instance, you do not need to specify this parameter.
	//
	// example:
	//
	// 500
	DiskSize *int32 `json:"DiskSize,omitempty" xml:"DiskSize,omitempty"`
	// The disk type. Valid values:
	//
	// - **0**: Ultra disk
	//
	// - **1**: SSD
	//
	// > If you create a Confluent instance, you do not need to specify this parameter.
	//
	// example:
	//
	// 1
	DiskType *string `json:"DiskType,omitempty" xml:"DiskType,omitempty"`
	// The subscription duration. Unit: months. Default value: 1. Valid values:
	//
	// - **Confluent instances: 1 or 12**
	//
	// - **ApsaraMQ for Kafka instances: 1**
	//
	// example:
	//
	// 1
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The Internet traffic bandwidth.
	//
	// - If **DeployType*	- is set to **4**, this parameter is required.
	//
	// - For the valid values, see [pay-as-you-go billing method](https://help.aliyun.com/document_detail/72142.html).
	//
	//
	// > If you create a Confluent instance, you do not need to specify this parameter.
	//
	// example:
	//
	// 3
	EipMax *int32 `json:"EipMax,omitempty" xml:"EipMax,omitempty"`
	// The traffic specification.
	//
	//
	//
	// - For the valid values, see [Billing](https://help.aliyun.com/document_detail/84737.html).
	//
	// > If you create a Confluent instance, you do not need to specify this parameter.
	//
	// example:
	//
	// alikafka.hw.2xlarge
	IoMaxSpec *string `json:"IoMaxSpec,omitempty" xml:"IoMaxSpec,omitempty"`
	// The billing method. Valid values:
	//
	// - **0**: Subscription
	//
	// - **4**: Subscription for Confluent instances
	//
	// example:
	//
	// 1
	PaidType *int32 `json:"PaidType,omitempty" xml:"PaidType,omitempty"`
	// The number of partitions to purchase.
	//
	// 	- For the valid values, see [Billing](https://help.aliyun.com/document_detail/84737.html).
	//
	// > If the instance is a Confluent instance, you do not need to specify this parameter.
	//
	// example:
	//
	// 1000
	PartitionNum *int32 `json:"PartitionNum,omitempty" xml:"PartitionNum,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The resource group ID.
	//
	// If you do not specify this parameter, the instance is added to the default resource group. You can view the resource group ID in the Resource Management console.
	//
	// example:
	//
	// rg-ac***********7q
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The edition.
	//
	// Valid values for ApsaraMQ for Kafka instances:
	//
	// - **normal**: Standard Edition (High Write)
	//
	// - **professional**: Professional Edition (High Write)
	//
	// - **professionalForHighRead**: Professional Edition (High Read)
	//
	// Valid values for Confluent instances:
	//
	// - **professional**: Professional Edition
	//
	// - **enterprise**: Enterprise Edition
	//
	// For more information, see [Billing](https://help.aliyun.com/document_detail/84737.html).
	//
	// example:
	//
	// professional
	SpecType *string `json:"SpecType,omitempty" xml:"SpecType,omitempty"`
	// The list of tags.
	Tag []*CreatePrePayInstanceRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreatePrePayInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePrePayInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreatePrePayInstanceRequest) GetConfluentConfig() *CreatePrePayInstanceRequestConfluentConfig {
	return s.ConfluentConfig
}

func (s *CreatePrePayInstanceRequest) GetDeployType() *int32 {
	return s.DeployType
}

func (s *CreatePrePayInstanceRequest) GetDiskSize() *int32 {
	return s.DiskSize
}

func (s *CreatePrePayInstanceRequest) GetDiskType() *string {
	return s.DiskType
}

func (s *CreatePrePayInstanceRequest) GetDuration() *int32 {
	return s.Duration
}

func (s *CreatePrePayInstanceRequest) GetEipMax() *int32 {
	return s.EipMax
}

func (s *CreatePrePayInstanceRequest) GetIoMaxSpec() *string {
	return s.IoMaxSpec
}

func (s *CreatePrePayInstanceRequest) GetPaidType() *int32 {
	return s.PaidType
}

func (s *CreatePrePayInstanceRequest) GetPartitionNum() *int32 {
	return s.PartitionNum
}

func (s *CreatePrePayInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreatePrePayInstanceRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreatePrePayInstanceRequest) GetSpecType() *string {
	return s.SpecType
}

func (s *CreatePrePayInstanceRequest) GetTag() []*CreatePrePayInstanceRequestTag {
	return s.Tag
}

func (s *CreatePrePayInstanceRequest) SetConfluentConfig(v *CreatePrePayInstanceRequestConfluentConfig) *CreatePrePayInstanceRequest {
	s.ConfluentConfig = v
	return s
}

func (s *CreatePrePayInstanceRequest) SetDeployType(v int32) *CreatePrePayInstanceRequest {
	s.DeployType = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetDiskSize(v int32) *CreatePrePayInstanceRequest {
	s.DiskSize = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetDiskType(v string) *CreatePrePayInstanceRequest {
	s.DiskType = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetDuration(v int32) *CreatePrePayInstanceRequest {
	s.Duration = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetEipMax(v int32) *CreatePrePayInstanceRequest {
	s.EipMax = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetIoMaxSpec(v string) *CreatePrePayInstanceRequest {
	s.IoMaxSpec = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetPaidType(v int32) *CreatePrePayInstanceRequest {
	s.PaidType = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetPartitionNum(v int32) *CreatePrePayInstanceRequest {
	s.PartitionNum = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetRegionId(v string) *CreatePrePayInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetResourceGroupId(v string) *CreatePrePayInstanceRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetSpecType(v string) *CreatePrePayInstanceRequest {
	s.SpecType = &v
	return s
}

func (s *CreatePrePayInstanceRequest) SetTag(v []*CreatePrePayInstanceRequestTag) *CreatePrePayInstanceRequest {
	s.Tag = v
	return s
}

func (s *CreatePrePayInstanceRequest) Validate() error {
	if s.ConfluentConfig != nil {
		if err := s.ConfluentConfig.Validate(); err != nil {
			return err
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

type CreatePrePayInstanceRequestConfluentConfig struct {
	// The platform version of the Confluent instance. Valid values: 7.8.2 and 8.2.1. If you select 7.8.2, you must configure ZooKeeper. If you select 8.2.1, you must configure KRaft Controller. You can configure only one of the two metadata components in a single request.
	//
	// example:
	//
	// 7.8.2
	ConfluentVersion *string `json:"ConfluentVersion,omitempty" xml:"ConfluentVersion,omitempty"`
	// The number of CPU cores for the Connect component.
	//
	// example:
	//
	// 4
	ConnectCU *int32 `json:"ConnectCU,omitempty" xml:"ConnectCU,omitempty"`
	// The number of replicas for the Connect component.
	//
	// example:
	//
	// 2
	ConnectReplica *int32 `json:"ConnectReplica,omitempty" xml:"ConnectReplica,omitempty"`
	// The number of CPU cores for the Control Center component.
	//
	// example:
	//
	// 4
	ControlCenterCU *int32 `json:"ControlCenterCU,omitempty" xml:"ControlCenterCU,omitempty"`
	// The number of replicas for the Control Center component.
	//
	// example:
	//
	// 1
	ControlCenterReplica *int32 `json:"ControlCenterReplica,omitempty" xml:"ControlCenterReplica,omitempty"`
	// The disk capacity of the Control Center component. Unit: GB.
	//
	// example:
	//
	// 300
	ControlCenterStorage *int32 `json:"ControlCenterStorage,omitempty" xml:"ControlCenterStorage,omitempty"`
	// The number of CPU cores for Kafka brokers.
	//
	// example:
	//
	// 4
	KafkaCU *int32 `json:"KafkaCU,omitempty" xml:"KafkaCU,omitempty"`
	// The number of replicas for Kafka brokers.
	//
	// example:
	//
	// 3
	KafkaReplica *int32 `json:"KafkaReplica,omitempty" xml:"KafkaReplica,omitempty"`
	// The number of CPU cores for the Kafka REST Proxy component.
	//
	// example:
	//
	// 4
	KafkaRestProxyCU *int32 `json:"KafkaRestProxyCU,omitempty" xml:"KafkaRestProxyCU,omitempty"`
	// The number of replicas for the Kafka REST Proxy component.
	//
	// example:
	//
	// 2
	KafkaRestProxyReplica *int32 `json:"KafkaRestProxyReplica,omitempty" xml:"KafkaRestProxyReplica,omitempty"`
	// The disk capacity of Kafka brokers. Unit: GB.
	//
	// example:
	//
	// 800
	KafkaStorage *int32 `json:"KafkaStorage,omitempty" xml:"KafkaStorage,omitempty"`
	// The number of CPU cores per node in the KRaft controller. Valid values: 2 to 20. When you create an instance in KRaft mode, you must configure this parameter together with KraftControllerStorage.
	//
	// example:
	//
	// 2
	KraftControllerCU *int32 `json:"KraftControllerCU,omitempty" xml:"KraftControllerCU,omitempty"`
	// The number of nodes in the KRaft controller. The value is fixed to 3. If you configure the KRaft controller but do not specify this parameter, the default value 3 is used.
	//
	// example:
	//
	// 3
	KraftControllerReplica *int32 `json:"KraftControllerReplica,omitempty" xml:"KraftControllerReplica,omitempty"`
	// The disk capacity per node in the KRaft controller. Unit: GB. Valid values: 100 to 30000. The value must be a multiple of 100. When you create an instance in KRaft mode, you must configure this parameter together with KraftControllerCU.
	//
	// example:
	//
	// 100
	KraftControllerStorage *int32 `json:"KraftControllerStorage,omitempty" xml:"KraftControllerStorage,omitempty"`
	// The number of CPU cores for the ksqlDB component.
	//
	// example:
	//
	// 4
	KsqlCU *int32 `json:"KsqlCU,omitempty" xml:"KsqlCU,omitempty"`
	// The list of additional ksqlDB instance configurations, excluding the default ksqlDB instance. Each element configures an independent ksqlDB instance. When you use this parameter, you must also configure KsqlCU, KsqlStorage, and KsqlReplica for the default instance. Each instance in the list is configured with node resources and the number of nodes separately.
	//
	// Example (list content):
	//
	// ```json
	KsqlList []*CreatePrePayInstanceRequestConfluentConfigKsqlList `json:"KsqlList,omitempty" xml:"KsqlList,omitempty" type:"Repeated"`
	// The number of replicas for the ksqlDB component.
	//
	// example:
	//
	// 2
	KsqlReplica *int32 `json:"KsqlReplica,omitempty" xml:"KsqlReplica,omitempty"`
	// The disk capacity of the ksqlDB component. Unit: GB.
	//
	// example:
	//
	// 100
	KsqlStorage *int32 `json:"KsqlStorage,omitempty" xml:"KsqlStorage,omitempty"`
	// The number of CPU cores for the Schema Registry component.
	//
	// example:
	//
	// 1
	SchemaRegistryCU *int32 `json:"SchemaRegistryCU,omitempty" xml:"SchemaRegistryCU,omitempty"`
	// The number of replicas for the Schema Registry component.
	//
	// example:
	//
	// 2
	SchemaRegistryReplica *int32 `json:"SchemaRegistryReplica,omitempty" xml:"SchemaRegistryReplica,omitempty"`
	// The number of CPU cores for the ZooKeeper component.
	//
	// example:
	//
	// 2
	ZooKeeperCU *int32 `json:"ZooKeeperCU,omitempty" xml:"ZooKeeperCU,omitempty"`
	// The number of replicas for the ZooKeeper component.
	//
	// example:
	//
	// 3
	ZooKeeperReplica *int32 `json:"ZooKeeperReplica,omitempty" xml:"ZooKeeperReplica,omitempty"`
	// The disk capacity of the ZooKeeper component. Unit: GB.
	//
	// example:
	//
	// 100
	ZooKeeperStorage *int32 `json:"ZooKeeperStorage,omitempty" xml:"ZooKeeperStorage,omitempty"`
}

func (s CreatePrePayInstanceRequestConfluentConfig) String() string {
	return dara.Prettify(s)
}

func (s CreatePrePayInstanceRequestConfluentConfig) GoString() string {
	return s.String()
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetConfluentVersion() *string {
	return s.ConfluentVersion
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetConnectCU() *int32 {
	return s.ConnectCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetConnectReplica() *int32 {
	return s.ConnectReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetControlCenterCU() *int32 {
	return s.ControlCenterCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetControlCenterReplica() *int32 {
	return s.ControlCenterReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetControlCenterStorage() *int32 {
	return s.ControlCenterStorage
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKafkaCU() *int32 {
	return s.KafkaCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKafkaReplica() *int32 {
	return s.KafkaReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKafkaRestProxyCU() *int32 {
	return s.KafkaRestProxyCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKafkaRestProxyReplica() *int32 {
	return s.KafkaRestProxyReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKafkaStorage() *int32 {
	return s.KafkaStorage
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKraftControllerCU() *int32 {
	return s.KraftControllerCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKraftControllerReplica() *int32 {
	return s.KraftControllerReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKraftControllerStorage() *int32 {
	return s.KraftControllerStorage
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKsqlCU() *int32 {
	return s.KsqlCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKsqlList() []*CreatePrePayInstanceRequestConfluentConfigKsqlList {
	return s.KsqlList
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKsqlReplica() *int32 {
	return s.KsqlReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetKsqlStorage() *int32 {
	return s.KsqlStorage
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetSchemaRegistryCU() *int32 {
	return s.SchemaRegistryCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetSchemaRegistryReplica() *int32 {
	return s.SchemaRegistryReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetZooKeeperCU() *int32 {
	return s.ZooKeeperCU
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetZooKeeperReplica() *int32 {
	return s.ZooKeeperReplica
}

func (s *CreatePrePayInstanceRequestConfluentConfig) GetZooKeeperStorage() *int32 {
	return s.ZooKeeperStorage
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetConfluentVersion(v string) *CreatePrePayInstanceRequestConfluentConfig {
	s.ConfluentVersion = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetConnectCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ConnectCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetConnectReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ConnectReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetControlCenterCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ControlCenterCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetControlCenterReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ControlCenterReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetControlCenterStorage(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ControlCenterStorage = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKafkaCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KafkaCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKafkaReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KafkaReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKafkaRestProxyCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KafkaRestProxyCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKafkaRestProxyReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KafkaRestProxyReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKafkaStorage(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KafkaStorage = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKraftControllerCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KraftControllerCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKraftControllerReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KraftControllerReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKraftControllerStorage(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KraftControllerStorage = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKsqlCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KsqlCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKsqlList(v []*CreatePrePayInstanceRequestConfluentConfigKsqlList) *CreatePrePayInstanceRequestConfluentConfig {
	s.KsqlList = v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKsqlReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KsqlReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetKsqlStorage(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.KsqlStorage = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetSchemaRegistryCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.SchemaRegistryCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetSchemaRegistryReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.SchemaRegistryReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetZooKeeperCU(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ZooKeeperCU = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetZooKeeperReplica(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ZooKeeperReplica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) SetZooKeeperStorage(v int32) *CreatePrePayInstanceRequestConfluentConfig {
	s.ZooKeeperStorage = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfig) Validate() error {
	if s.KsqlList != nil {
		for _, item := range s.KsqlList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreatePrePayInstanceRequestConfluentConfigKsqlList struct {
	// The identifier of the additional ksqlDB instance. It is used to distinguish multiple ksqlDB instances under the same Confluent instance and generate the corresponding service name. Each instance must use a different non-empty identifier, and the original identifier must be retained for subsequent specification changes. Example: 0.
	//
	// example:
	//
	// 0
	InternalId *string `json:"InternalId,omitempty" xml:"InternalId,omitempty"`
	// The number of CPU cores per node in the ksqlDB instance. Valid values: 1 to 20.
	//
	// example:
	//
	// 1
	Cu *int32 `json:"cu,omitempty" xml:"cu,omitempty"`
	// The number of nodes in the ksqlDB instance. Valid values: 1 to 20.
	//
	// example:
	//
	// 1
	Replica *int32 `json:"replica,omitempty" xml:"replica,omitempty"`
	// The disk capacity per node in the ksqlDB instance. Unit: GB. Valid values: 100 to 30000. The value must be a multiple of 100.
	//
	// example:
	//
	// 100
	Storage *int32 `json:"storage,omitempty" xml:"storage,omitempty"`
	// The component type. Set the value to KSQLDB. Example: KSQLDB.
	//
	// example:
	//
	// KSQLDB
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreatePrePayInstanceRequestConfluentConfigKsqlList) String() string {
	return dara.Prettify(s)
}

func (s CreatePrePayInstanceRequestConfluentConfigKsqlList) GoString() string {
	return s.String()
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) GetInternalId() *string {
	return s.InternalId
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) GetCu() *int32 {
	return s.Cu
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) GetReplica() *int32 {
	return s.Replica
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) GetStorage() *int32 {
	return s.Storage
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) GetType() *string {
	return s.Type
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) SetInternalId(v string) *CreatePrePayInstanceRequestConfluentConfigKsqlList {
	s.InternalId = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) SetCu(v int32) *CreatePrePayInstanceRequestConfluentConfigKsqlList {
	s.Cu = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) SetReplica(v int32) *CreatePrePayInstanceRequestConfluentConfigKsqlList {
	s.Replica = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) SetStorage(v int32) *CreatePrePayInstanceRequestConfluentConfigKsqlList {
	s.Storage = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) SetType(v string) *CreatePrePayInstanceRequestConfluentConfigKsqlList {
	s.Type = &v
	return s
}

func (s *CreatePrePayInstanceRequestConfluentConfigKsqlList) Validate() error {
	return dara.Validate(s)
}

type CreatePrePayInstanceRequestTag struct {
	// The tag key of the resource.
	//
	// - N ranges from 1 to 20.
	//
	// - If this parameter is left empty, all tag keys are matched.
	//
	// - The tag key can be up to 128 characters in length. It cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// This parameter is required.
	//
	// example:
	//
	// FinanceDept
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource.
	//
	// - N ranges from 1 to 20.
	//
	// - The tag value can be empty.
	//
	// - The tag value can be up to 128 characters in length. It cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreatePrePayInstanceRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreatePrePayInstanceRequestTag) GoString() string {
	return s.String()
}

func (s *CreatePrePayInstanceRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreatePrePayInstanceRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreatePrePayInstanceRequestTag) SetKey(v string) *CreatePrePayInstanceRequestTag {
	s.Key = &v
	return s
}

func (s *CreatePrePayInstanceRequestTag) SetValue(v string) *CreatePrePayInstanceRequestTag {
	s.Value = &v
	return s
}

func (s *CreatePrePayInstanceRequestTag) Validate() error {
	return dara.Validate(s)
}
