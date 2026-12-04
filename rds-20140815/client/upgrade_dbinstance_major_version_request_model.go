// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeDBInstanceMajorVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowDDL(v bool) *UpgradeDBInstanceMajorVersionRequest
	GetAllowDDL() *bool
	SetCollectStatMode(v string) *UpgradeDBInstanceMajorVersionRequest
	GetCollectStatMode() *string
	SetCustomExtraInfo(v string) *UpgradeDBInstanceMajorVersionRequest
	GetCustomExtraInfo() *string
	SetDBInstanceClass(v string) *UpgradeDBInstanceMajorVersionRequest
	GetDBInstanceClass() *string
	SetDBInstanceId(v string) *UpgradeDBInstanceMajorVersionRequest
	GetDBInstanceId() *string
	SetDBInstanceStorage(v int32) *UpgradeDBInstanceMajorVersionRequest
	GetDBInstanceStorage() *int32
	SetDBInstanceStorageType(v string) *UpgradeDBInstanceMajorVersionRequest
	GetDBInstanceStorageType() *string
	SetInstanceNetworkType(v string) *UpgradeDBInstanceMajorVersionRequest
	GetInstanceNetworkType() *string
	SetPayType(v string) *UpgradeDBInstanceMajorVersionRequest
	GetPayType() *string
	SetPeriod(v string) *UpgradeDBInstanceMajorVersionRequest
	GetPeriod() *string
	SetPrivateIpAddress(v string) *UpgradeDBInstanceMajorVersionRequest
	GetPrivateIpAddress() *string
	SetResourceOwnerId(v int64) *UpgradeDBInstanceMajorVersionRequest
	GetResourceOwnerId() *int64
	SetSwitchOver(v string) *UpgradeDBInstanceMajorVersionRequest
	GetSwitchOver() *string
	SetSwitchTime(v string) *UpgradeDBInstanceMajorVersionRequest
	GetSwitchTime() *string
	SetSwitchTimeMode(v string) *UpgradeDBInstanceMajorVersionRequest
	GetSwitchTimeMode() *string
	SetTargetMajorVersion(v string) *UpgradeDBInstanceMajorVersionRequest
	GetTargetMajorVersion() *string
	SetUpgradeMode(v string) *UpgradeDBInstanceMajorVersionRequest
	GetUpgradeMode() *string
	SetUsedTime(v string) *UpgradeDBInstanceMajorVersionRequest
	GetUsedTime() *string
	SetVPCId(v string) *UpgradeDBInstanceMajorVersionRequest
	GetVPCId() *string
	SetVSwitchId(v string) *UpgradeDBInstanceMajorVersionRequest
	GetVSwitchId() *string
	SetZoneId(v string) *UpgradeDBInstanceMajorVersionRequest
	GetZoneId() *string
	SetZoneIdSlave1(v string) *UpgradeDBInstanceMajorVersionRequest
	GetZoneIdSlave1() *string
	SetZoneIdSlave2(v string) *UpgradeDBInstanceMajorVersionRequest
	GetZoneIdSlave2() *string
}

type UpgradeDBInstanceMajorVersionRequest struct {
	AllowDDL *bool `json:"AllowDDL,omitempty" xml:"AllowDDL,omitempty"`
	// The time when statistics information is collected for the database.
	//
	// - **Before**: Collects statistics information before the switchover. This ensures business stability. If the instance has a large data volume, the upgrade may take a long time.
	//
	// - **After**: Collects statistics information after the switchover. This speeds up the instance upgrade. Accessing tables for which no statistics information is generated after the upgrade may result in inaccurate execution plans and even database breakdown during peak hours.
	//
	// > If you do not perform a switchover, collecting statistics information before the switchover means collecting statistics information before the new instance enables read and write operations, and collecting statistics information after the switchover means collecting statistics information after the new instance enables read and write operations.
	//
	// example:
	//
	// After
	CollectStatMode *string `json:"CollectStatMode,omitempty" xml:"CollectStatMode,omitempty"`
	// An internal reserved parameter. You do not need to configure this parameter.
	//
	// example:
	//
	// An internal reserved parameter. You do not need to configure this parameter
	CustomExtraInfo *string `json:"CustomExtraInfo,omitempty" xml:"CustomExtraInfo,omitempty"`
	// The instance type after the upgrade. The CPU and memory configurations must be greater than or equal to those of the original instance. If **UpgradeMode*	- is set to **inPlaceUpgrade*	- or **zeroDownTimeUpgrade**, you **do not need to configure*	- this parameter.
	//
	// For example, if the original instance type is `pg.n2.small.2c` with 1 vCPU and 2 GB of memory, you can upgrade it to `pg.n2.medium.2c` with 2 vCPUs and 4 GB of memory.
	//
	// > For more information about the instance type codes of ApsaraDB RDS for PostgreSQL, see [Primary ApsaraDB RDS for PostgreSQL instance types](https://help.aliyun.com/document_detail/276990.html).
	//
	// example:
	//
	// pg.n2.medium.2c
	DBInstanceClass *string `json:"DBInstanceClass,omitempty" xml:"DBInstanceClass,omitempty"`
	// The original instance ID.
	//
	// example:
	//
	// pgm-bp1gm3yh0ht1****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The storage capacity of the instance after the upgrade. Unit: GB. If **UpgradeMode*	- is set to **inPlaceUpgrade*	- or **zeroDownTimeUpgrade**, you **do not need to configure*	- this parameter.
	//
	// Valid values:
	//
	// - **PL1 ESSD cloud disk**: 20 GB to 3,200 GB
	//
	// - **PL2 ESSD cloud disk**: 500 GB to 3,200 GB
	//
	// - **PL3 ESSD cloud disk**: 1,500 GB to 3,200 GB
	//
	// - **Premium ESSD cloud disk**: 40 GB to 2,000 GB
	//
	// > When you perform a major engine version upgrade for an instance with Premium Local SSDs, storage capacity reduction is supported. For more information about the minimum storage capacity that you can select, see [Upgrade the major engine version of the database](https://help.aliyun.com/document_detail/203309.html).
	//
	// example:
	//
	// 20
	DBInstanceStorage *int32 `json:"DBInstanceStorage,omitempty" xml:"DBInstanceStorage,omitempty"`
	// The storage type of the instance after the upgrade.
	//
	// Valid values:
	//
	// - **cloud_ssd**: standard SSD cloud disk
	//
	// - **cloud_essd**: PL1 ESSD cloud disk
	//
	// - **cloud_essd2**: PL2 ESSD cloud disk
	//
	// - **cloud_essd3**: PL3 ESSD cloud disk
	//
	// - **general_essd**: Premium ESSD cloud disk
	//
	// The major engine version upgrade feature is based on cloud disk snapshots. The following storage types are supported after the upgrade:
	//
	// - If the original instance uses standard SSD cloud disks, you can select standard SSD cloud disks.
	//
	// - If the original instance uses ESSD cloud disks, you can select PL1 ESSD cloud disks, PL2 ESSD cloud disks, PL3 ESSD cloud disks, or Premium ESSD cloud disks.
	//
	// - If the original instance uses Premium Local SSDs, you can select PL1 ESSD cloud disks, PL2 ESSD cloud disks, PL3 ESSD cloud disks, or Premium ESSD cloud disks.
	//
	// example:
	//
	// cloud_essd
	DBInstanceStorageType *string `json:"DBInstanceStorageType,omitempty" xml:"DBInstanceStorageType,omitempty"`
	// The network type of the instance after the upgrade. Set the value to VPC. Only VPC-connected instances support major engine version upgrades.
	//
	// If the network type is classic network, switch the network type to VPC first. For more information about how to view or switch the network type, see [Change the network type of an instance](https://help.aliyun.com/document_detail/96761.html).
	//
	// example:
	//
	// VPC
	InstanceNetworkType *string `json:"InstanceNetworkType,omitempty" xml:"InstanceNetworkType,omitempty"`
	// The billing method. Set the value to Postpaid, which indicates the pay-as-you-go billing method.
	//
	// > If you need to change the billing method of the instance after the upgrade, see [Switch the billing method of an instance from pay-as-you-go to subscription](https://help.aliyun.com/document_detail/96743.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// Postpaid
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// A reserved parameter. You do not need to configure this parameter.
	//
	// example:
	//
	// Month
	Period *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// The internal IP address of the target instance. You do not need to configure this parameter. The system automatically assigns an IP address based on the VPCId and vSwitchId parameters.
	//
	// example:
	//
	// 172.16.XX.XX
	PrivateIpAddress *string `json:"PrivateIpAddress,omitempty" xml:"PrivateIpAddress,omitempty"`
	ResourceOwnerId  *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The switchover configuration. Specify whether to switch traffic to the new version instance based on your business requirements.
	//
	// Valid values:
	//
	// - **true**: Switchover. The system automatically switches traffic. This option is typically used to execute a formal upgrade after you confirm that your business can run stably on the new version.
	//
	// - **false**: No switchover. The system does not automatically switch traffic. This option is typically used to test the compatibility of your current business with the new version before a formal upgrade.
	//
	// > - If you choose to perform automatic switchover:
	//
	// >     - No backoff is supported after the switchover. Proceed with caution.
	//
	// >     - During the switchover procedure, the original instance becomes read-only and data cannot be written. Make sure that you perform the switchover during off-peak hours.
	//
	// >     - If read-only instances are created for the original instance, you cannot perform automatic switchover. You can only upgrade the instance without automatic switchover, and the original read-only instances are not cloned. After the upgrade is complete, you must create new read-only instances for the new version instance.
	//
	// > - If you choose not to perform automatic switchover:
	//
	// >     - The business on the original instance is not affected during the migration.
	//
	// >     - If you upgrade the instance without automatic switchover, you must change the database endpoint in your application to the endpoint of the new instance after the migration is complete. For more information about how to view the endpoint, see [View or change the internal and public endpoints and port numbers](https://help.aliyun.com/document_detail/96788.html).
	//
	// example:
	//
	// false
	SwitchOver *string `json:"SwitchOver,omitempty" xml:"SwitchOver,omitempty"`
	// A reserved parameter. You do not need to configure this parameter.
	//
	// example:
	//
	// 2021-07-10T13:15:12Z
	SwitchTime *string `json:"SwitchTime,omitempty" xml:"SwitchTime,omitempty"`
	// The time when the switchover is performed. This parameter is used together with SwitchOver and takes effect only when **SwitchOver*	- is set to **true**.
	//
	// Valid values:
	//
	// - **Immediate**: The switchover takes effect immediately.
	//
	// - **MaintainTime**: The switchover takes effect within the maintenance window. You can call the ModifyDBInstanceMaintainTime operation to modify the maintenance window.
	//
	// example:
	//
	// Immediate
	SwitchTimeMode *string `json:"SwitchTimeMode,omitempty" xml:"SwitchTimeMode,omitempty"`
	// The target major engine version of the instance after the upgrade. The value must be the same as the target version in the settings when you execute the pre-upgrade check.
	//
	// > You can invoke the UpgradeDBInstanceMajorVersionPrecheck operation to execute a pre-upgrade check for a major engine version upgrade.
	//
	// example:
	//
	// 13.0
	TargetMajorVersion *string `json:"TargetMajorVersion,omitempty" xml:"TargetMajorVersion,omitempty"`
	// The upgrade mode. If **SwitchOver*	- is set to **true**, you must configure this parameter. Valid values:
	//
	// - **inPlaceUpgrade**: In-place upgrade. The major engine version upgrade task is performed on the original instance, and no new version instance is created. The major engine version of the original instance is upgraded, and the original instance will inherit its original orders, instance name, tags, CloudMonitor alert rules, and backup rules.
	//
	// - **blueGreenDeployment**: Blue-green deployment. The major engine version upgrade retains the original instance and creates a new version instance. You are not charged for the new instance while it is being created. After the new instance is created, fees are generated, and the billing method may change. After the upgrade is complete, both the original instance and the new instance generate fees, and the new instance does not enjoy the discounts of the original instance.
	//
	// - **zeroDownTimeUpgrade**: Zero-downtime upgrade. The system uses pg_upgrade to upgrade the original instance to the target version and implements incremental updates through native logical replication. Manual switchover is supported during the upgrade procedure, and you can verify the new version instance before the switchover. From the start of the upgrade to the manual switchover, the instance can maintain normal read and write operations. During the switchover, the read-only duration of the instance is measured in seconds.
	//
	// example:
	//
	// inPlaceUpgrade
	UpgradeMode *string `json:"UpgradeMode,omitempty" xml:"UpgradeMode,omitempty"`
	// A reserved parameter. You do not need to configure this parameter.
	//
	// example:
	//
	// 1
	UsedTime *string `json:"UsedTime,omitempty" xml:"UsedTime,omitempty"`
	// The VPC ID. If **UpgradeMode*	- is set to **inPlaceUpgrade*	- or **zeroDownTimeUpgrade**, you **do not need to configure*	- this parameter.
	//
	// You can call the DescribeDBInstanceAttribute operation to view the VPC ID of the original instance.
	//
	// example:
	//
	// vpc-bp1opxu1zkhn00gzv****
	VPCId *string `json:"VPCId,omitempty" xml:"VPCId,omitempty"`
	// The vSwitch ID of the target instance. If **UpgradeMode*	- is set to **inPlaceUpgrade*	- or **zeroDownTimeUpgrade**, you **do not need to configure*	- this parameter.
	//
	// - If the original instance is a Basic Edition instance, configure the vSwitch ID of the target instance.
	//
	// - If the original instance is a high availability series instance, you can configure the vSwitch IDs of the target primary and secondary instances, separated by commas (,).
	//
	// > The configured vSwitch of the target instance must be in the same zone as the original instance. You can invoke the DescribeVSwitches operation to query the vSwitch ID.
	//
	// example:
	//
	// vsw-bp10aqj6o4lclxdrm****,vsw-bp10aqj6o4lclxdrm****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The ID of the target primary zone. If **UpgradeMode*	- is set to **inPlaceUpgrade*	- or **zeroDownTimeUpgrade**, you **do not need to configure*	- this parameter.
	//
	// You can call the DescribeRegions operation to view the zone ID.
	//
	// ApsaraDB RDS for PostgreSQL supports deploying the new instance in a different zone within the same region as the original instance after the upgrade.
	//
	// example:
	//
	// cn-hangzhou-j
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
	// The ID of the target secondary zone. You can configure this parameter only when the original instance is a high availability series instance. If **UpgradeMode*	- is set to **inPlaceUpgrade*	- or **zeroDownTimeUpgrade**, you **do not need to configure*	- this parameter.
	//
	// ApsaraDB RDS for PostgreSQL supports deploying the new secondary instance in a different zone within the same region as the original instance after the upgrade.
	//
	// You can invoke the DescribeRegions operation to view the zone ID.
	//
	// example:
	//
	// cn-hangzhou-j
	ZoneIdSlave1 *string `json:"ZoneIdSlave1,omitempty" xml:"ZoneIdSlave1,omitempty"`
	// A reserved parameter. You do not need to configure this parameter.
	//
	// example:
	//
	// cn-hangzhou-j
	ZoneIdSlave2 *string `json:"ZoneIdSlave2,omitempty" xml:"ZoneIdSlave2,omitempty"`
}

func (s UpgradeDBInstanceMajorVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeDBInstanceMajorVersionRequest) GoString() string {
	return s.String()
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetAllowDDL() *bool {
	return s.AllowDDL
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetCollectStatMode() *string {
	return s.CollectStatMode
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetCustomExtraInfo() *string {
	return s.CustomExtraInfo
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetDBInstanceClass() *string {
	return s.DBInstanceClass
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetDBInstanceStorage() *int32 {
	return s.DBInstanceStorage
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetDBInstanceStorageType() *string {
	return s.DBInstanceStorageType
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetInstanceNetworkType() *string {
	return s.InstanceNetworkType
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetPayType() *string {
	return s.PayType
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetPeriod() *string {
	return s.Period
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetPrivateIpAddress() *string {
	return s.PrivateIpAddress
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetSwitchOver() *string {
	return s.SwitchOver
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetSwitchTime() *string {
	return s.SwitchTime
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetSwitchTimeMode() *string {
	return s.SwitchTimeMode
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetTargetMajorVersion() *string {
	return s.TargetMajorVersion
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetUpgradeMode() *string {
	return s.UpgradeMode
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetUsedTime() *string {
	return s.UsedTime
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetVPCId() *string {
	return s.VPCId
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetZoneIdSlave1() *string {
	return s.ZoneIdSlave1
}

func (s *UpgradeDBInstanceMajorVersionRequest) GetZoneIdSlave2() *string {
	return s.ZoneIdSlave2
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetAllowDDL(v bool) *UpgradeDBInstanceMajorVersionRequest {
	s.AllowDDL = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetCollectStatMode(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.CollectStatMode = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetCustomExtraInfo(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.CustomExtraInfo = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetDBInstanceClass(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.DBInstanceClass = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetDBInstanceId(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.DBInstanceId = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetDBInstanceStorage(v int32) *UpgradeDBInstanceMajorVersionRequest {
	s.DBInstanceStorage = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetDBInstanceStorageType(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.DBInstanceStorageType = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetInstanceNetworkType(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.InstanceNetworkType = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetPayType(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.PayType = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetPeriod(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.Period = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetPrivateIpAddress(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.PrivateIpAddress = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetResourceOwnerId(v int64) *UpgradeDBInstanceMajorVersionRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetSwitchOver(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.SwitchOver = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetSwitchTime(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.SwitchTime = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetSwitchTimeMode(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.SwitchTimeMode = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetTargetMajorVersion(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.TargetMajorVersion = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetUpgradeMode(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.UpgradeMode = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetUsedTime(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.UsedTime = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetVPCId(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.VPCId = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetVSwitchId(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.VSwitchId = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetZoneId(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.ZoneId = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetZoneIdSlave1(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.ZoneIdSlave1 = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) SetZoneIdSlave2(v string) *UpgradeDBInstanceMajorVersionRequest {
	s.ZoneIdSlave2 = &v
	return s
}

func (s *UpgradeDBInstanceMajorVersionRequest) Validate() error {
	return dara.Validate(s)
}
