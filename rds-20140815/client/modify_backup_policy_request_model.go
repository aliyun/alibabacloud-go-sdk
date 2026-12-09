// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyBackupPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdvancedDataPolicies(v []*ModifyBackupPolicyRequestAdvancedDataPolicies) *ModifyBackupPolicyRequest
	GetAdvancedDataPolicies() []*ModifyBackupPolicyRequestAdvancedDataPolicies
	SetAdvancedLogPolicies(v []*ModifyBackupPolicyRequestAdvancedLogPolicies) *ModifyBackupPolicyRequest
	GetAdvancedLogPolicies() []*ModifyBackupPolicyRequestAdvancedLogPolicies
	SetArchiveBackupKeepCount(v int32) *ModifyBackupPolicyRequest
	GetArchiveBackupKeepCount() *int32
	SetArchiveBackupKeepPolicy(v string) *ModifyBackupPolicyRequest
	GetArchiveBackupKeepPolicy() *string
	SetArchiveBackupRetentionPeriod(v string) *ModifyBackupPolicyRequest
	GetArchiveBackupRetentionPeriod() *string
	SetBackupInterval(v string) *ModifyBackupPolicyRequest
	GetBackupInterval() *string
	SetBackupLog(v string) *ModifyBackupPolicyRequest
	GetBackupLog() *string
	SetBackupMethod(v string) *ModifyBackupPolicyRequest
	GetBackupMethod() *string
	SetBackupPolicyMode(v string) *ModifyBackupPolicyRequest
	GetBackupPolicyMode() *string
	SetBackupPriority(v int32) *ModifyBackupPolicyRequest
	GetBackupPriority() *int32
	SetBackupRetentionPeriod(v string) *ModifyBackupPolicyRequest
	GetBackupRetentionPeriod() *string
	SetCategory(v string) *ModifyBackupPolicyRequest
	GetCategory() *string
	SetCompressType(v string) *ModifyBackupPolicyRequest
	GetCompressType() *string
	SetDBInstanceId(v string) *ModifyBackupPolicyRequest
	GetDBInstanceId() *string
	SetDisablePublicAccess(v bool) *ModifyBackupPolicyRequest
	GetDisablePublicAccess() *bool
	SetEnableAdvancedBackupPolicy(v int32) *ModifyBackupPolicyRequest
	GetEnableAdvancedBackupPolicy() *int32
	SetEnableBackupLog(v string) *ModifyBackupPolicyRequest
	GetEnableBackupLog() *string
	SetEnableImmutableBackup(v bool) *ModifyBackupPolicyRequest
	GetEnableImmutableBackup() *bool
	SetEnableIncrementDataBackup(v bool) *ModifyBackupPolicyRequest
	GetEnableIncrementDataBackup() *bool
	SetEnablePitrProtection(v bool) *ModifyBackupPolicyRequest
	GetEnablePitrProtection() *bool
	SetHighFrequencyBackupRetentionPeriod(v int32) *ModifyBackupPolicyRequest
	GetHighFrequencyBackupRetentionPeriod() *int32
	SetHighSpaceUsageProtection(v string) *ModifyBackupPolicyRequest
	GetHighSpaceUsageProtection() *string
	SetIncBackupInterval(v int32) *ModifyBackupPolicyRequest
	GetIncBackupInterval() *int32
	SetIncrementBackupRetentionPeriod(v int32) *ModifyBackupPolicyRequest
	GetIncrementBackupRetentionPeriod() *int32
	SetLocalLogRetentionHours(v string) *ModifyBackupPolicyRequest
	GetLocalLogRetentionHours() *string
	SetLocalLogRetentionSpace(v string) *ModifyBackupPolicyRequest
	GetLocalLogRetentionSpace() *string
	SetLogBackupFrequency(v string) *ModifyBackupPolicyRequest
	GetLogBackupFrequency() *string
	SetLogBackupLocalRetentionNumber(v int32) *ModifyBackupPolicyRequest
	GetLogBackupLocalRetentionNumber() *int32
	SetLogBackupRetentionPeriod(v string) *ModifyBackupPolicyRequest
	GetLogBackupRetentionPeriod() *string
	SetOwnerAccount(v string) *ModifyBackupPolicyRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyBackupPolicyRequest
	GetOwnerId() *int64
	SetPreferredBackupPeriod(v string) *ModifyBackupPolicyRequest
	GetPreferredBackupPeriod() *string
	SetPreferredBackupTime(v string) *ModifyBackupPolicyRequest
	GetPreferredBackupTime() *string
	SetReleasedKeepPolicy(v string) *ModifyBackupPolicyRequest
	GetReleasedKeepPolicy() *string
	SetResourceOwnerAccount(v string) *ModifyBackupPolicyRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyBackupPolicyRequest
	GetResourceOwnerId() *int64
}

type ModifyBackupPolicyRequest struct {
	// The list of advanced data backup policies.
	AdvancedDataPolicies []*ModifyBackupPolicyRequestAdvancedDataPolicies `json:"AdvancedDataPolicies,omitempty" xml:"AdvancedDataPolicies,omitempty" type:"Repeated"`
	// The list of advanced log backup policies.
	AdvancedLogPolicies []*ModifyBackupPolicyRequestAdvancedLogPolicies `json:"AdvancedLogPolicies,omitempty" xml:"AdvancedLogPolicies,omitempty" type:"Repeated"`
	// The number of archive backups to retain. Default value: **1**. Valid values:
	//
	// 	- If **ArchiveBackupKeepPolicy*	- is set to **ByMonth**, valid values are **1*	- to **31**.
	//
	// 	- If **ArchiveBackupKeepPolicy*	- is set to **ByWeek**, valid values are **1*	- to **7**.
	//
	// > 	- If **ArchiveBackupKeepPolicy*	- is set to **KeepAll**, you do not need to specify this parameter.
	//
	// > 	- This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// 1
	ArchiveBackupKeepCount *int32 `json:"ArchiveBackupKeepCount,omitempty" xml:"ArchiveBackupKeepCount,omitempty"`
	// The retention period of archive backups. The number of backups that can be retained within this period is determined by **ArchiveBackupKeepCount**. Default value: **0**. Valid values:
	//
	// 	- **ByMonth**: month
	//
	// 	- **ByWeek**: week
	//
	// 	- **KeepAll**: all
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// ByMonth
	ArchiveBackupKeepPolicy *string `json:"ArchiveBackupKeepPolicy,omitempty" xml:"ArchiveBackupKeepPolicy,omitempty"`
	// The number of days for which archive backups are retained. Default value: **0**, which indicates that archive backup is disabled. Valid values: **30*	- to **1095**.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// 365
	ArchiveBackupRetentionPeriod *string `json:"ArchiveBackupRetentionPeriod,omitempty" xml:"ArchiveBackupRetentionPeriod,omitempty"`
	// The snapshot backup frequency. Valid values:
	//
	// 	- **15**: 15 minutes.
	//
	// 	- **30**: 30 minutes.
	//
	// 	- **60**: 60 minutes.
	//
	// 	- **120**: 120 minutes.
	//
	// 	- **180**: 180 minutes.
	//
	// 	- **240**: 240 minutes.
	//
	// 	- **360**: 360 minutes.
	//
	// 	- **480**: 480 minutes.
	//
	// 	- **720**: 720 minutes.
	//
	// > 	- This parameter and the **PreferredBackupPeriod*	- parameter determine the backup policy together.
	//
	// > 	- The ApsaraDB RDS for MySQL instance must be a cloud disk instance of the High-availability Edition or Cluster Edition running MySQL 5.7 or 8.0.
	//
	// > 	- The ApsaraDB RDS for PostgreSQL instance must be a cloud disk instance.
	//
	// > 	- [Snapshot backup](https://help.aliyun.com/document_detail/211143.html) must be **enabled*	- for the ApsaraDB RDS for SQL Server instance.
	//
	// > 	- This parameter does not take effect when **Category*	- is set to **Flash**.
	//
	// > 	- This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// 30
	BackupInterval *string `json:"BackupInterval,omitempty" xml:"BackupInterval,omitempty"`
	// Specifies whether to enable log backup. Valid values:
	//
	// 	- **Enable**: enables log backup.
	//
	// 	- **Disabled**: disables log backup.
	//
	// **For ApsaraDB RDS for SQL Server instances**, log backup is enabled by default and cannot be disabled. However, you can modify the log backup frequency as follows:
	//
	// - **Every 5 minutes**: Set BackupLog to Enable and leave LogBackupFrequency empty. For more information, see [5-minute log backup](https://help.aliyun.com/document_detail/2861729.html). **This configuration is not supported when the secondary instance is prioritized for backup (BackupPriority is set to 1). Otherwise, an error is reported.**
	//
	// - **Every 30 minutes**: Leave BackupLog empty and set LogBackupFrequency to LogInterval.
	//
	// - **Consistent with data backup**: Leave both BackupLog and LogBackupFrequency empty.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**. It is used to enable or disable log backup.
	//
	// example:
	//
	// Enable
	BackupLog *string `json:"BackupLog,omitempty" xml:"BackupLog,omitempty"`
	// The backup method for **ApsaraDB RDS for SQL Server instances that use cloud disks**. Valid values:
	//
	// 	- **Physical*	- (default): physical backup.
	//
	// 	- **Snapshot**: snapshot backup.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// Physical
	BackupMethod *string `json:"BackupMethod,omitempty" xml:"BackupMethod,omitempty"`
	// The backup type. Valid values:
	//
	// 	- **DataBackupPolicy**: data backup
	//
	// 	- **LogBackupPolicy**: log backup
	//
	// example:
	//
	// DataBackupPolicy
	BackupPolicyMode *string `json:"BackupPolicyMode,omitempty" xml:"BackupPolicyMode,omitempty"`
	// The setting for [secondary instance backup](https://help.aliyun.com/document_detail/95717.html) of **ApsaraDB RDS for SQL Server Cluster Edition*	- instances. Valid values:
	//
	// - **1**: prioritizes the secondary instance.
	//
	// - **2**: forces the primary instance.
	//
	//
	//
	// > - This parameter takes effect only when **BackupMethod*	- is set to **Physical**. If **BackupMethod*	- is set to **Snapshot**, ApsaraDB RDS for SQL Server Cluster Edition instances forcibly perform backups on the primary instance.
	//
	// > - After you set **BackupPriority*	- to **1*	- to prioritize the secondary instance, the **5-minute log backup*	- policy (BackupLog is set to Enable and LogBackupFrequency is left empty) is not supported. Otherwise, an error is reported. Set the log backup frequency to every 30 minutes or consistent with data backup.
	//
	// example:
	//
	// 2
	BackupPriority *int32 `json:"BackupPriority,omitempty" xml:"BackupPriority,omitempty"`
	// The number of days for which data backups are retained. Valid values: **7*	- to **730**.
	//
	// > 	- This parameter is required when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// > 	- This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// 7
	BackupRetentionPeriod *string `json:"BackupRetentionPeriod,omitempty" xml:"BackupRetentionPeriod,omitempty"`
	// Specifies whether to enable backup within seconds. Valid values:
	//
	// 	- **Flash**: enables backup within seconds.
	//
	// 	- **Standard**: disables backup within seconds.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// Standard
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The backup compression method. Valid values:
	//
	// 	- **0**: no compression.
	//
	// 	- **1**: zlib compression. The format is tar.gz.
	//
	// 	- **2**: parallel zlib compression.
	//
	// 	- **4**: QuickLZ compression. The format is xb.gz. This method is supported only for ApsaraDB RDS for MySQL 5.6 and 5.7, and ApsaraDB RDS for PostgreSQL. You can use this compression method for [restoration of individual databases and tables](https://help.aliyun.com/document_detail/103175.html).
	//
	// 	- **8**: QuickLZ compression. The format is xb.gz. This method is supported only for ApsaraDB RDS for MySQL 8.0. Restoration of individual databases and tables is not supported.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// 4
	CompressType *string `json:"CompressType,omitempty" xml:"CompressType,omitempty"`
	// Instance ID of the instance. You can call the DescribeDBInstances operation to query instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-uf6wjk5****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// Specifies whether to disable the public download URL for backups. Valid values:
	//
	// - True: yes.
	//
	// - False: no.
	//
	// example:
	//
	// False
	DisablePublicAccess *bool `json:"DisablePublicAccess,omitempty" xml:"DisablePublicAccess,omitempty"`
	// Specifies whether to enable the advanced backup policy. If you set this parameter to 1, both the advanced data backup policy and the advanced log backup policy are configured.
	//
	// example:
	//
	// 1
	EnableAdvancedBackupPolicy *int32 `json:"EnableAdvancedBackupPolicy,omitempty" xml:"EnableAdvancedBackupPolicy,omitempty"`
	// Specifies whether to enable instance log backup for **ApsaraDB RDS for MySQL**, **ApsaraDB RDS for PostgreSQL**, and **ApsaraDB RDS for MariaDB*	- instances. Valid values:
	//
	// 	- **True*	- or **1**: enables instance log backup.
	//
	// 	- **False*	- or **0**: shutdown.
	//
	// > - Instance log backup is enabled by default and cannot be shut down for **ApsaraDB RDS for SQL Server*	- instances. Therefore, you do not need to configure this parameter for ApsaraDB RDS for SQL Server instances.
	//
	// > - This parameter takes effect only when **BackupPolicyMode*	- is set to **LogBackupPolicy**. It is used to enable or disable instance log backup.
	//
	// example:
	//
	// 1
	EnableBackupLog *string `json:"EnableBackupLog,omitempty" xml:"EnableBackupLog,omitempty"`
	// - **Specifies whether to enable the immutable backup feature**
	//
	//   - **Valid values**: Only `true` is supported. If you pass other values, an error is reported. **If you do not pass this parameter, the feature remains disabled**.
	//
	//   - **Limits**: This parameter is supported only for ApsaraDB RDS for PostgreSQL and takes effect only when `EnableAdvancedBackupPolicy` is set to 1.
	//
	//   - **⚠️ Important**: After this feature is enabled, it **cannot be disabled**. Carefully evaluate the impact on your business before you proceed.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// true
	EnableImmutableBackup *bool `json:"EnableImmutableBackup,omitempty" xml:"EnableImmutableBackup,omitempty"`
	// Specifies whether to enable incremental backup for **ApsaraDB RDS for SQL Server instances that use cloud disks*	- and **ApsaraDB RDS for MySQL instances that use local SSDs**. Valid values:
	//
	// 	- **False*	- (default): disables incremental backup.
	//
	// 	- **True**: enables incremental backup.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// False
	EnableIncrementDataBackup *bool `json:"EnableIncrementDataBackup,omitempty" xml:"EnableIncrementDataBackup,omitempty"`
	// Specifies whether to enable point-in-time recovery (PITR) for **ApsaraDB RDS for MySQL*	- instances. Valid values:
	//
	// - **True**: enables PITR.
	//
	// - **False**: disables PITR.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy*	- and **BackupLog*	- is set to **Enable**. For more information, see [Configure a point-in-time recovery policy](https://help.aliyun.com/document_detail/2666046.html).
	//
	// example:
	//
	// True
	EnablePitrProtection *bool `json:"EnablePitrProtection,omitempty" xml:"EnablePitrProtection,omitempty"`
	// The retention period of high-frequency backups. This parameter takes effect only when the sparse retention policy is enabled for ApsaraDB RDS for MySQL instances that use cloud disks.
	//
	// example:
	//
	// 7
	HighFrequencyBackupRetentionPeriod *int32 `json:"HighFrequencyBackupRetentionPeriod,omitempty" xml:"HighFrequencyBackupRetentionPeriod,omitempty"`
	// Specifies whether to unconditionally delete binary log files when the storage usage of an **ApsaraDB RDS for MySQL*	- instance exceeds 80% or the remaining storage is less than 5 GB. Valid values: **Enable*	- and **Disable**. By default, this parameter is not modified.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **LogBackupPolicy**. In this case, this parameter is required.
	//
	// example:
	//
	// Enable
	HighSpaceUsageProtection *string `json:"HighSpaceUsageProtection,omitempty" xml:"HighSpaceUsageProtection,omitempty"`
	// The high-frequency incremental backup frequency for **ApsaraDB RDS for MySQL instances that use local SSDs**. Valid values:
	//
	// 	- **60**: 60 minutes.
	//
	// 	- **120**: 120 minutes.
	//
	// 	- **240**: 240 minutes.
	//
	// 	- **360**: 360 minutes.
	//
	// 	- **720**: 720 minutes.
	//
	// > This parameter takes effect only when **EnableIncrementDataBackup*	- is set to **True**.
	//
	// example:
	//
	// 120
	IncBackupInterval *int32 `json:"IncBackupInterval,omitempty" xml:"IncBackupInterval,omitempty"`
	// The retention period of incremental backups. This parameter takes effect only when the sparse retention policy is enabled for ApsaraDB RDS for MySQL instances that use local SSDs.
	//
	// example:
	//
	// 7
	IncrementBackupRetentionPeriod *int32 `json:"IncrementBackupRetentionPeriod,omitempty" xml:"IncrementBackupRetentionPeriod,omitempty"`
	// The number of hours for which instance log backups are retained for **ApsaraDB RDS for MySQL*	- instances. Valid values: **0*	- to **168*	- (7 × 24). A value of 0 indicates that instance log backups are not retained.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **LogBackupPolicy**. In this case, this parameter is required.
	//
	// example:
	//
	// 18
	LocalLogRetentionHours *string `json:"LocalLogRetentionHours,omitempty" xml:"LocalLogRetentionHours,omitempty"`
	// The maximum usage of the local log circular space for **ApsaraDB RDS for MySQL*	- instances. If the usage exceeds this value, the earliest binary log files are deleted until the usage drops below this value. Valid values: **0*	- to **50**. By default, this parameter is not modified.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **LogBackupPolicy**. In this case, this parameter is required.
	//
	// example:
	//
	// 30
	LocalLogRetentionSpace *string `json:"LocalLogRetentionSpace,omitempty" xml:"LocalLogRetentionSpace,omitempty"`
	// The log backup frequency for **ApsaraDB RDS for SQL Server*	- instances. Valid values:
	//
	// 	- **LogInterval**: every 30 minutes.
	//
	// 	- **Empty*	- (no value required): every 5 minutes or consistent with data backup.
	//
	// > This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// LogInterval
	LogBackupFrequency *string `json:"LogBackupFrequency,omitempty" xml:"LogBackupFrequency,omitempty"`
	// The number of local binary log files to retain. Default value: **60**. Valid values: **6*	- to **100**.
	//
	// > 	- This parameter takes effect only when **BackupPolicyMode*	- is set to **LogBackupPolicy**.
	//
	// > 	- If the instance is an ApsaraDB RDS for MySQL instance, you can set this parameter to -1, which indicates that the number of local binary log files to retain is not limited.
	//
	// example:
	//
	// 60
	LogBackupLocalRetentionNumber *int32 `json:"LogBackupLocalRetentionNumber,omitempty" xml:"LogBackupLocalRetentionNumber,omitempty"`
	// The number of days for which log backups are retained. Valid values: **7*	- to **730**. The value cannot be greater than the number of days for which data backups are retained.
	//
	// > 	- When log backup is enabled, you can specify the number of days for which log backup files are retained. This parameter is supported only for ApsaraDB RDS for MySQL and ApsaraDB RDS for PostgreSQL instances.
	//
	// > 	- This parameter takes effect when **BackupPolicyMode*	- is set to **DataBackupPolicy*	- or **LogBackupPolicy**.
	//
	// example:
	//
	// 7
	LogBackupRetentionPeriod *string `json:"LogBackupRetentionPeriod,omitempty" xml:"LogBackupRetentionPeriod,omitempty"`
	OwnerAccount             *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId                  *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The backup cycle. You must specify at least two days. Separate multiple values with commas (,). Valid values:
	//
	// 	- **Monday**: Monday
	//
	// 	- **Tuesday**: Tuesday
	//
	// 	- **Wednesday**: Wednesday
	//
	// 	- **Thursday**: Thursday
	//
	// 	- **Friday**: Friday
	//
	// 	- **Saturday**: Saturday
	//
	// 	- **Sunday**: Sunday
	//
	// > 	- This parameter and the **BackupInterval*	- parameter determine the backup policy together. For example, if this parameter is set to Saturday and Sunday, and the **BackupInterval*	- parameter is set to 30 minutes, a backup is executed every 30 minutes on Saturdays and Sundays.
	//
	// > 	- This parameter is required when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// > 	- This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// Monday
	PreferredBackupPeriod *string `json:"PreferredBackupPeriod,omitempty" xml:"PreferredBackupPeriod,omitempty"`
	// The time when the backup task is executed. Format: <i>HH:mm</i>Z-<i>HH:mm</i>Z (UTC time).
	//
	// > 	- This parameter is required when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// > 	- This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// example:
	//
	// 00:00Z-01:00Z
	PreferredBackupTime *string `json:"PreferredBackupTime,omitempty" xml:"PreferredBackupTime,omitempty"`
	// The archive backup data retention policy for deleted **ApsaraDB RDS for MySQL*	- instances. Valid values:
	//
	// 	- **None**: does not retain backups.
	//
	// 	- **Lastest**: retains the last backup.
	//
	// 	- **All**: retains all backups.
	//
	// > - This parameter takes effect only when **BackupPolicyMode*	- is set to **DataBackupPolicy**.
	//
	// > - For an RDS MySQL cloud disk instance purchased on or after February 1, 2024, the default value of ReleasedKeepPolicy is **Lastest**. For an instance with Premium Local SSDs, the default value is **None**. For feature details, see [Backups of deleted instances](https://help.aliyun.com/document_detail/2836955.html).
	//
	// example:
	//
	// None
	ReleasedKeepPolicy   *string `json:"ReleasedKeepPolicy,omitempty" xml:"ReleasedKeepPolicy,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ModifyBackupPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyBackupPolicyRequest) GoString() string {
	return s.String()
}

func (s *ModifyBackupPolicyRequest) GetAdvancedDataPolicies() []*ModifyBackupPolicyRequestAdvancedDataPolicies {
	return s.AdvancedDataPolicies
}

func (s *ModifyBackupPolicyRequest) GetAdvancedLogPolicies() []*ModifyBackupPolicyRequestAdvancedLogPolicies {
	return s.AdvancedLogPolicies
}

func (s *ModifyBackupPolicyRequest) GetArchiveBackupKeepCount() *int32 {
	return s.ArchiveBackupKeepCount
}

func (s *ModifyBackupPolicyRequest) GetArchiveBackupKeepPolicy() *string {
	return s.ArchiveBackupKeepPolicy
}

func (s *ModifyBackupPolicyRequest) GetArchiveBackupRetentionPeriod() *string {
	return s.ArchiveBackupRetentionPeriod
}

func (s *ModifyBackupPolicyRequest) GetBackupInterval() *string {
	return s.BackupInterval
}

func (s *ModifyBackupPolicyRequest) GetBackupLog() *string {
	return s.BackupLog
}

func (s *ModifyBackupPolicyRequest) GetBackupMethod() *string {
	return s.BackupMethod
}

func (s *ModifyBackupPolicyRequest) GetBackupPolicyMode() *string {
	return s.BackupPolicyMode
}

func (s *ModifyBackupPolicyRequest) GetBackupPriority() *int32 {
	return s.BackupPriority
}

func (s *ModifyBackupPolicyRequest) GetBackupRetentionPeriod() *string {
	return s.BackupRetentionPeriod
}

func (s *ModifyBackupPolicyRequest) GetCategory() *string {
	return s.Category
}

func (s *ModifyBackupPolicyRequest) GetCompressType() *string {
	return s.CompressType
}

func (s *ModifyBackupPolicyRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyBackupPolicyRequest) GetDisablePublicAccess() *bool {
	return s.DisablePublicAccess
}

func (s *ModifyBackupPolicyRequest) GetEnableAdvancedBackupPolicy() *int32 {
	return s.EnableAdvancedBackupPolicy
}

func (s *ModifyBackupPolicyRequest) GetEnableBackupLog() *string {
	return s.EnableBackupLog
}

func (s *ModifyBackupPolicyRequest) GetEnableImmutableBackup() *bool {
	return s.EnableImmutableBackup
}

func (s *ModifyBackupPolicyRequest) GetEnableIncrementDataBackup() *bool {
	return s.EnableIncrementDataBackup
}

func (s *ModifyBackupPolicyRequest) GetEnablePitrProtection() *bool {
	return s.EnablePitrProtection
}

func (s *ModifyBackupPolicyRequest) GetHighFrequencyBackupRetentionPeriod() *int32 {
	return s.HighFrequencyBackupRetentionPeriod
}

func (s *ModifyBackupPolicyRequest) GetHighSpaceUsageProtection() *string {
	return s.HighSpaceUsageProtection
}

func (s *ModifyBackupPolicyRequest) GetIncBackupInterval() *int32 {
	return s.IncBackupInterval
}

func (s *ModifyBackupPolicyRequest) GetIncrementBackupRetentionPeriod() *int32 {
	return s.IncrementBackupRetentionPeriod
}

func (s *ModifyBackupPolicyRequest) GetLocalLogRetentionHours() *string {
	return s.LocalLogRetentionHours
}

func (s *ModifyBackupPolicyRequest) GetLocalLogRetentionSpace() *string {
	return s.LocalLogRetentionSpace
}

func (s *ModifyBackupPolicyRequest) GetLogBackupFrequency() *string {
	return s.LogBackupFrequency
}

func (s *ModifyBackupPolicyRequest) GetLogBackupLocalRetentionNumber() *int32 {
	return s.LogBackupLocalRetentionNumber
}

func (s *ModifyBackupPolicyRequest) GetLogBackupRetentionPeriod() *string {
	return s.LogBackupRetentionPeriod
}

func (s *ModifyBackupPolicyRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyBackupPolicyRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyBackupPolicyRequest) GetPreferredBackupPeriod() *string {
	return s.PreferredBackupPeriod
}

func (s *ModifyBackupPolicyRequest) GetPreferredBackupTime() *string {
	return s.PreferredBackupTime
}

func (s *ModifyBackupPolicyRequest) GetReleasedKeepPolicy() *string {
	return s.ReleasedKeepPolicy
}

func (s *ModifyBackupPolicyRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyBackupPolicyRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyBackupPolicyRequest) SetAdvancedDataPolicies(v []*ModifyBackupPolicyRequestAdvancedDataPolicies) *ModifyBackupPolicyRequest {
	s.AdvancedDataPolicies = v
	return s
}

func (s *ModifyBackupPolicyRequest) SetAdvancedLogPolicies(v []*ModifyBackupPolicyRequestAdvancedLogPolicies) *ModifyBackupPolicyRequest {
	s.AdvancedLogPolicies = v
	return s
}

func (s *ModifyBackupPolicyRequest) SetArchiveBackupKeepCount(v int32) *ModifyBackupPolicyRequest {
	s.ArchiveBackupKeepCount = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetArchiveBackupKeepPolicy(v string) *ModifyBackupPolicyRequest {
	s.ArchiveBackupKeepPolicy = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetArchiveBackupRetentionPeriod(v string) *ModifyBackupPolicyRequest {
	s.ArchiveBackupRetentionPeriod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetBackupInterval(v string) *ModifyBackupPolicyRequest {
	s.BackupInterval = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetBackupLog(v string) *ModifyBackupPolicyRequest {
	s.BackupLog = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetBackupMethod(v string) *ModifyBackupPolicyRequest {
	s.BackupMethod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetBackupPolicyMode(v string) *ModifyBackupPolicyRequest {
	s.BackupPolicyMode = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetBackupPriority(v int32) *ModifyBackupPolicyRequest {
	s.BackupPriority = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetBackupRetentionPeriod(v string) *ModifyBackupPolicyRequest {
	s.BackupRetentionPeriod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetCategory(v string) *ModifyBackupPolicyRequest {
	s.Category = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetCompressType(v string) *ModifyBackupPolicyRequest {
	s.CompressType = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetDBInstanceId(v string) *ModifyBackupPolicyRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetDisablePublicAccess(v bool) *ModifyBackupPolicyRequest {
	s.DisablePublicAccess = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetEnableAdvancedBackupPolicy(v int32) *ModifyBackupPolicyRequest {
	s.EnableAdvancedBackupPolicy = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetEnableBackupLog(v string) *ModifyBackupPolicyRequest {
	s.EnableBackupLog = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetEnableImmutableBackup(v bool) *ModifyBackupPolicyRequest {
	s.EnableImmutableBackup = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetEnableIncrementDataBackup(v bool) *ModifyBackupPolicyRequest {
	s.EnableIncrementDataBackup = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetEnablePitrProtection(v bool) *ModifyBackupPolicyRequest {
	s.EnablePitrProtection = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetHighFrequencyBackupRetentionPeriod(v int32) *ModifyBackupPolicyRequest {
	s.HighFrequencyBackupRetentionPeriod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetHighSpaceUsageProtection(v string) *ModifyBackupPolicyRequest {
	s.HighSpaceUsageProtection = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetIncBackupInterval(v int32) *ModifyBackupPolicyRequest {
	s.IncBackupInterval = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetIncrementBackupRetentionPeriod(v int32) *ModifyBackupPolicyRequest {
	s.IncrementBackupRetentionPeriod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetLocalLogRetentionHours(v string) *ModifyBackupPolicyRequest {
	s.LocalLogRetentionHours = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetLocalLogRetentionSpace(v string) *ModifyBackupPolicyRequest {
	s.LocalLogRetentionSpace = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetLogBackupFrequency(v string) *ModifyBackupPolicyRequest {
	s.LogBackupFrequency = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetLogBackupLocalRetentionNumber(v int32) *ModifyBackupPolicyRequest {
	s.LogBackupLocalRetentionNumber = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetLogBackupRetentionPeriod(v string) *ModifyBackupPolicyRequest {
	s.LogBackupRetentionPeriod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetOwnerAccount(v string) *ModifyBackupPolicyRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetOwnerId(v int64) *ModifyBackupPolicyRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetPreferredBackupPeriod(v string) *ModifyBackupPolicyRequest {
	s.PreferredBackupPeriod = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetPreferredBackupTime(v string) *ModifyBackupPolicyRequest {
	s.PreferredBackupTime = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetReleasedKeepPolicy(v string) *ModifyBackupPolicyRequest {
	s.ReleasedKeepPolicy = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetResourceOwnerAccount(v string) *ModifyBackupPolicyRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyBackupPolicyRequest) SetResourceOwnerId(v int64) *ModifyBackupPolicyRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyBackupPolicyRequest) Validate() error {
	if s.AdvancedDataPolicies != nil {
		for _, item := range s.AdvancedDataPolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.AdvancedLogPolicies != nil {
		for _, item := range s.AdvancedLogPolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyBackupPolicyRequestAdvancedDataPolicies struct {
	// The operation on this sub-policy. Valid values:
	//
	// - CREATE: creates a sub-policy.
	//
	// - UPDATE: updates a sub-policy.
	//
	// - DELETE: deletes a sub-policy.
	//
	// example:
	//
	// delete/update
	ActionType *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	// The backup type. Valid values:
	//
	// - F: full backup.
	//
	// - L: log backup. This value takes effect only for ApsaraDB RDS for SQL Server.
	//
	// example:
	//
	// F
	BakType *string `json:"BakType,omitempty" xml:"BakType,omitempty"`
	// The region ID of the destination region for data backup.
	//
	// example:
	//
	// ap-northeast-1
	DestRegion *string `json:"DestRegion,omitempty" xml:"DestRegion,omitempty"`
	// The type of the destination storage pool. Valid values:
	//
	// - level1: level-1 storage.
	//
	// - level2Cross: cross-region backup.
	//
	// - level2: same-region backup.
	//
	// example:
	//
	// level1
	DestType *string `json:"DestType,omitempty" xml:"DestType,omitempty"`
	// The filter option. Valid values:
	//
	// - backupInterval: fixed interval.
	//
	// - dayOfWeek: fixed day of the week.
	//
	// example:
	//
	// dayOfWeek
	FilterKey *string `json:"FilterKey,omitempty" xml:"FilterKey,omitempty"`
	// The filter type. Valid value: crontab, which indicates periodic backup.
	//
	// example:
	//
	// crontab
	FilterType *string `json:"FilterType,omitempty" xml:"FilterType,omitempty"`
	// The filter condition value for data backup. If the filter option is crontab, enter a cron expression.
	//
	// - If FilterKey is set to backupInterval, this value specifies the backup interval in minutes.
	//
	// - If FilterKey is set to dayOfWeek, this value specifies the day of the week for backup.
	//
	// example:
	//
	// 0 2 	- 	- 1-5
	FilterValue *string `json:"FilterValue,omitempty" xml:"FilterValue,omitempty"`
	// Specifies whether to retain only one data backup per day.
	OnlyPreserveOneEachDay *bool `json:"OnlyPreserveOneEachDay,omitempty" xml:"OnlyPreserveOneEachDay,omitempty"`
	// Specifies whether to retain only one data backup per hour.
	OnlyPreserveOneEachHour *bool `json:"OnlyPreserveOneEachHour,omitempty" xml:"OnlyPreserveOneEachHour,omitempty"`
	// The retention type. Valid values:
	//
	// - delay: fixed retention period.
	//
	// - never: long-term retention (LTR).
	//
	// example:
	//
	// delay
	RetentionType *string `json:"RetentionType,omitempty" xml:"RetentionType,omitempty"`
	// The number of days for which data backups are retained. This parameter takes effect only when RetentionType is set to delay.
	//
	// example:
	//
	// 365
	RetentionValue *int32 `json:"RetentionValue,omitempty" xml:"RetentionValue,omitempty"`
	// The region ID of the source region for data backup.
	//
	// example:
	//
	// cn-beijing
	SrcRegion *string `json:"SrcRegion,omitempty" xml:"SrcRegion,omitempty"`
	// The type of the source storage pool.
	//
	// example:
	//
	// db
	SrcType *string `json:"SrcType,omitempty" xml:"SrcType,omitempty"`
	// The ID of the sub-backup policy.
	//
	// example:
	//
	// cb875ec7f9809b284f02b88a229061ce
	StrategyId *string `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ModifyBackupPolicyRequestAdvancedDataPolicies) String() string {
	return dara.Prettify(s)
}

func (s ModifyBackupPolicyRequestAdvancedDataPolicies) GoString() string {
	return s.String()
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetActionType() *string {
	return s.ActionType
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetBakType() *string {
	return s.BakType
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetDestRegion() *string {
	return s.DestRegion
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetDestType() *string {
	return s.DestType
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetFilterKey() *string {
	return s.FilterKey
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetFilterType() *string {
	return s.FilterType
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetFilterValue() *string {
	return s.FilterValue
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetOnlyPreserveOneEachDay() *bool {
	return s.OnlyPreserveOneEachDay
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetOnlyPreserveOneEachHour() *bool {
	return s.OnlyPreserveOneEachHour
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetRetentionType() *string {
	return s.RetentionType
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetRetentionValue() *int32 {
	return s.RetentionValue
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetSrcRegion() *string {
	return s.SrcRegion
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetSrcType() *string {
	return s.SrcType
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) GetStrategyId() *string {
	return s.StrategyId
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetActionType(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.ActionType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetBakType(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.BakType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetDestRegion(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.DestRegion = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetDestType(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.DestType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetFilterKey(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.FilterKey = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetFilterType(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.FilterType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetFilterValue(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.FilterValue = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetOnlyPreserveOneEachDay(v bool) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.OnlyPreserveOneEachDay = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetOnlyPreserveOneEachHour(v bool) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.OnlyPreserveOneEachHour = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetRetentionType(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.RetentionType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetRetentionValue(v int32) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.RetentionValue = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetSrcRegion(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.SrcRegion = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetSrcType(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.SrcType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) SetStrategyId(v string) *ModifyBackupPolicyRequestAdvancedDataPolicies {
	s.StrategyId = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedDataPolicies) Validate() error {
	return dara.Validate(s)
}

type ModifyBackupPolicyRequestAdvancedLogPolicies struct {
	// The operation on this sub-policy. Valid values:
	//
	// - CREATE: creates a sub-policy.
	//
	// - UPDATE: updates a sub-policy.
	//
	// - DELETE: deletes a sub-policy.
	//
	// example:
	//
	// update
	ActionType *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	// The region ID of the destination region for log backup.
	//
	// example:
	//
	// ap-northeast-1
	DestRegion *string `json:"DestRegion,omitempty" xml:"DestRegion,omitempty"`
	// The type of the destination storage pool. Valid values:
	//
	// - level1: level-1 storage.
	//
	// - level2Cross: cross-region backup.
	//
	// - level2: same-region backup.
	//
	// example:
	//
	// level1
	DestType *string `json:"DestType,omitempty" xml:"DestType,omitempty"`
	// The flag that indicates whether log backup is enabled. Pass an integer.
	//
	// example:
	//
	// 1
	EnableLogBackup *int32 `json:"EnableLogBackup,omitempty" xml:"EnableLogBackup,omitempty"`
	// The filter option. Valid values:
	//
	// - backupInterval: fixed interval.
	//
	// - dayOfWeek: fixed day of the week.
	//
	// example:
	//
	// dayOfWeek
	FilterKey *string `json:"FilterKey,omitempty" xml:"FilterKey,omitempty"`
	// The filter condition value for log backup. If the filter option is crontab, enter a cron expression.
	//
	// - If FilterKey is set to backupInterval, this value specifies the backup interval in minutes.
	//
	// - If FilterKey is set to dayOfWeek, this value specifies the day of the week for backup.
	//
	// example:
	//
	// 0 2 	- 	- 1-5
	FilterValue *string `json:"FilterValue,omitempty" xml:"FilterValue,omitempty"`
	// The log retention type. Valid values:
	//
	// - delay: fixed retention period.
	//
	// - never: long-term retention (LTR).
	//
	// example:
	//
	// delay
	LogRetentionType *string `json:"LogRetentionType,omitempty" xml:"LogRetentionType,omitempty"`
	// The number of days for which logs are retained. This parameter takes effect only when LogRetentionType is set to delay.
	//
	// example:
	//
	// 7
	LogRetentionValue *int32 `json:"LogRetentionValue,omitempty" xml:"LogRetentionValue,omitempty"`
	// The region ID of the source region for log backup.
	//
	// example:
	//
	// cn-beijing
	SrcRegion *string `json:"SrcRegion,omitempty" xml:"SrcRegion,omitempty"`
	// The type of the source storage pool.
	//
	// example:
	//
	// db
	SrcType *string `json:"SrcType,omitempty" xml:"SrcType,omitempty"`
	// The ID of the sub-backup policy.
	//
	// example:
	//
	// cb875ec7f9809b284f02b88a229061ce
	StrategyId *string `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s ModifyBackupPolicyRequestAdvancedLogPolicies) String() string {
	return dara.Prettify(s)
}

func (s ModifyBackupPolicyRequestAdvancedLogPolicies) GoString() string {
	return s.String()
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetActionType() *string {
	return s.ActionType
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetDestRegion() *string {
	return s.DestRegion
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetDestType() *string {
	return s.DestType
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetEnableLogBackup() *int32 {
	return s.EnableLogBackup
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetFilterKey() *string {
	return s.FilterKey
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetFilterValue() *string {
	return s.FilterValue
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetLogRetentionType() *string {
	return s.LogRetentionType
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetLogRetentionValue() *int32 {
	return s.LogRetentionValue
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetSrcRegion() *string {
	return s.SrcRegion
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetSrcType() *string {
	return s.SrcType
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) GetStrategyId() *string {
	return s.StrategyId
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetActionType(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.ActionType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetDestRegion(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.DestRegion = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetDestType(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.DestType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetEnableLogBackup(v int32) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.EnableLogBackup = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetFilterKey(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.FilterKey = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetFilterValue(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.FilterValue = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetLogRetentionType(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.LogRetentionType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetLogRetentionValue(v int32) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.LogRetentionValue = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetSrcRegion(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.SrcRegion = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetSrcType(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.SrcType = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) SetStrategyId(v string) *ModifyBackupPolicyRequestAdvancedLogPolicies {
	s.StrategyId = &v
	return s
}

func (s *ModifyBackupPolicyRequestAdvancedLogPolicies) Validate() error {
	return dara.Validate(s)
}
