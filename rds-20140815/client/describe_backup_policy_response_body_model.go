// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAdvancedBackupPolicyEnabled(v bool) *DescribeBackupPolicyResponseBody
	GetAdvancedBackupPolicyEnabled() *bool
	SetAdvancedDataPolicies(v *DescribeBackupPolicyResponseBodyAdvancedDataPolicies) *DescribeBackupPolicyResponseBody
	GetAdvancedDataPolicies() *DescribeBackupPolicyResponseBodyAdvancedDataPolicies
	SetAdvancedLogPolicies(v *DescribeBackupPolicyResponseBodyAdvancedLogPolicies) *DescribeBackupPolicyResponseBody
	GetAdvancedLogPolicies() *DescribeBackupPolicyResponseBodyAdvancedLogPolicies
	SetArchiveBackupKeepCount(v string) *DescribeBackupPolicyResponseBody
	GetArchiveBackupKeepCount() *string
	SetArchiveBackupKeepPolicy(v string) *DescribeBackupPolicyResponseBody
	GetArchiveBackupKeepPolicy() *string
	SetArchiveBackupRetentionPeriod(v string) *DescribeBackupPolicyResponseBody
	GetArchiveBackupRetentionPeriod() *string
	SetBackupInterval(v string) *DescribeBackupPolicyResponseBody
	GetBackupInterval() *string
	SetBackupLog(v string) *DescribeBackupPolicyResponseBody
	GetBackupLog() *string
	SetBackupMethod(v string) *DescribeBackupPolicyResponseBody
	GetBackupMethod() *string
	SetBackupPriority(v int32) *DescribeBackupPolicyResponseBody
	GetBackupPriority() *int32
	SetBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody
	GetBackupRetentionPeriod() *int32
	SetCategory(v string) *DescribeBackupPolicyResponseBody
	GetCategory() *string
	SetCompressType(v string) *DescribeBackupPolicyResponseBody
	GetCompressType() *string
	SetDisablePublicAccess(v bool) *DescribeBackupPolicyResponseBody
	GetDisablePublicAccess() *bool
	SetEnableBackupLog(v string) *DescribeBackupPolicyResponseBody
	GetEnableBackupLog() *string
	SetEnableImmutableBackup(v bool) *DescribeBackupPolicyResponseBody
	GetEnableImmutableBackup() *bool
	SetEnableIncrementDataBackup(v bool) *DescribeBackupPolicyResponseBody
	GetEnableIncrementDataBackup() *bool
	SetEnablePitrProtection(v bool) *DescribeBackupPolicyResponseBody
	GetEnablePitrProtection() *bool
	SetHighFrequencyBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody
	GetHighFrequencyBackupRetentionPeriod() *int32
	SetHighSpaceUsageProtection(v string) *DescribeBackupPolicyResponseBody
	GetHighSpaceUsageProtection() *string
	SetIncBackupInterval(v int32) *DescribeBackupPolicyResponseBody
	GetIncBackupInterval() *int32
	SetIncrementBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody
	GetIncrementBackupRetentionPeriod() *int32
	SetLocalLogRetentionHours(v int32) *DescribeBackupPolicyResponseBody
	GetLocalLogRetentionHours() *int32
	SetLocalLogRetentionSpace(v string) *DescribeBackupPolicyResponseBody
	GetLocalLogRetentionSpace() *string
	SetLogBackupFrequency(v string) *DescribeBackupPolicyResponseBody
	GetLogBackupFrequency() *string
	SetLogBackupLocalRetentionNumber(v int32) *DescribeBackupPolicyResponseBody
	GetLogBackupLocalRetentionNumber() *int32
	SetLogBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody
	GetLogBackupRetentionPeriod() *int32
	SetPitrRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody
	GetPitrRetentionPeriod() *int32
	SetPreferredBackupPeriod(v string) *DescribeBackupPolicyResponseBody
	GetPreferredBackupPeriod() *string
	SetPreferredBackupTime(v string) *DescribeBackupPolicyResponseBody
	GetPreferredBackupTime() *string
	SetPreferredNextBackupTime(v string) *DescribeBackupPolicyResponseBody
	GetPreferredNextBackupTime() *string
	SetReleasedKeepPolicy(v string) *DescribeBackupPolicyResponseBody
	GetReleasedKeepPolicy() *string
	SetRequestId(v string) *DescribeBackupPolicyResponseBody
	GetRequestId() *string
	SetSupportModifyBackupPriority(v bool) *DescribeBackupPolicyResponseBody
	GetSupportModifyBackupPriority() *bool
	SetSupportReleasedKeep(v int32) *DescribeBackupPolicyResponseBody
	GetSupportReleasedKeep() *int32
	SetSupportVolumeShadowCopy(v int32) *DescribeBackupPolicyResponseBody
	GetSupportVolumeShadowCopy() *int32
	SetSupportsHighFrequencyBackup(v int64) *DescribeBackupPolicyResponseBody
	GetSupportsHighFrequencyBackup() *int64
}

type DescribeBackupPolicyResponseBody struct {
	// Indicates whether the advanced backup policy is enabled.
	//
	// example:
	//
	// false
	AdvancedBackupPolicyEnabled *bool                                                 `json:"AdvancedBackupPolicyEnabled,omitempty" xml:"AdvancedBackupPolicyEnabled,omitempty"`
	AdvancedDataPolicies        *DescribeBackupPolicyResponseBodyAdvancedDataPolicies `json:"AdvancedDataPolicies,omitempty" xml:"AdvancedDataPolicies,omitempty" type:"Struct"`
	AdvancedLogPolicies         *DescribeBackupPolicyResponseBodyAdvancedLogPolicies  `json:"AdvancedLogPolicies,omitempty" xml:"AdvancedLogPolicies,omitempty" type:"Struct"`
	// The number of archived backups retained for a **MySQL*	- instance.
	//
	// example:
	//
	// 1
	ArchiveBackupKeepCount *string `json:"ArchiveBackupKeepCount,omitempty" xml:"ArchiveBackupKeepCount,omitempty"`
	// The retention period of archived backups for a **MySQL*	- instance.
	//
	// example:
	//
	// ByMonth
	ArchiveBackupKeepPolicy *string `json:"ArchiveBackupKeepPolicy,omitempty" xml:"ArchiveBackupKeepPolicy,omitempty"`
	// The number of days for which archived backups are retained for a **MySQL*	- instance.
	//
	// example:
	//
	// 365
	ArchiveBackupRetentionPeriod *string `json:"ArchiveBackupRetentionPeriod,omitempty" xml:"ArchiveBackupRetentionPeriod,omitempty"`
	// The backup interval. Unit: minutes.
	//
	// 	- For a MySQL instance: the [snapshot backup frequency](https://help.aliyun.com/document_detail/98818.html), not the snapshot backup cycle.
	//
	// 	- For an SQL Server instance: the log backup frequency.
	//
	// example:
	//
	// 30
	BackupInterval *string `json:"BackupInterval,omitempty" xml:"BackupInterval,omitempty"`
	// Indicates whether log backup is enabled. Valid values:
	//
	// 	- **Enable**: yes
	//
	// 	- **Disabled**: no
	//
	// **For an SQL Server instance:**
	//
	// - **Enable*	- is returned only when instance log backup frequency is **every 5 minutes**.
	//
	// - **Disabled*	- is returned when instance log backup frequency is **every 30 minutes*	- or **the same as the data backup frequency**. **Refer to the BackupInterval value for accurate information**.
	//
	// example:
	//
	// Enable
	BackupLog *string `json:"BackupLog,omitempty" xml:"BackupLog,omitempty"`
	// The backup method for an **SQL Server instance with cloud disks**. Valid values:
	//
	// 	- **Physical**: physical backup
	//
	// 	- **Snapshot**: snapshot backup
	//
	// example:
	//
	// Physical
	BackupMethod *string `json:"BackupMethod,omitempty" xml:"BackupMethod,omitempty"`
	// The secondary instance backup setting for an **SQL Server Enterprise Edition*	- instance. Valid values:
	//
	// - **1**: prefer secondary instance
	//
	// - **2**: force primary instance
	//
	// > This parameter is returned only when SupportModifyBackupPriority is True.
	//
	// example:
	//
	// 2
	BackupPriority *int32 `json:"BackupPriority,omitempty" xml:"BackupPriority,omitempty"`
	// The number of days for which data backups are retained.
	//
	// example:
	//
	// 7
	BackupRetentionPeriod *int32 `json:"BackupRetentionPeriod,omitempty" xml:"BackupRetentionPeriod,omitempty"`
	// Indicates whether backup within seconds is enabled for **MySQL*	- and **PostgreSQL*	- instances. Valid values:
	//
	// - **Flash**: enabled
	//
	// - **Standard**: disabled
	//
	// > This parameter takes effect only when the **BackupPolicyMode*	- parameter is set to **DataBackupPolicy**.
	//
	// example:
	//
	// Standard
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The backup compression method. Valid values:
	//
	// 	- **0**: no compression
	//
	// 	- **1**: zlib compression
	//
	// 	- **2**: parallel zlib compression
	//
	// 	- **4**: quicklz compression with database and table restoration enabled
	//
	// 	- **8**: quicklz compression without database and table restoration supported
	//
	// example:
	//
	// 1
	CompressType *string `json:"CompressType,omitempty" xml:"CompressType,omitempty"`
	// Indicates whether the public download URL for backups is disabled. Valid values:
	//
	// - True: yes
	//
	// - False: no
	//
	// example:
	//
	// False
	DisablePublicAccess *bool `json:"DisablePublicAccess,omitempty" xml:"DisablePublicAccess,omitempty"`
	// Indicates whether log backup is enabled. Valid values:
	//
	// 	- **1**: enabled
	//
	// 	- **0**: disabled
	//
	// **For an SQL Server instance:**
	//
	// - **1*	- is returned only when instance log backup frequency is **every 5 minutes**.
	//
	// - **0*	- is returned when instance log backup frequency is **every 30 minutes*	- or **the same as the data backup frequency**. **Refer to the BackupInterval value for accurate information**.
	//
	// example:
	//
	// 1
	EnableBackupLog *string `json:"EnableBackupLog,omitempty" xml:"EnableBackupLog,omitempty"`
	// Indicates whether immutable backup is enabled. This parameter takes effect only when Engine is set to PostgreSQL.
	//
	// example:
	//
	// False
	EnableImmutableBackup *bool `json:"EnableImmutableBackup,omitempty" xml:"EnableImmutableBackup,omitempty"`
	// Indicates whether incremental backup is enabled for an **SQL Server*	- instance. Valid values:
	//
	// 	- **True**: yes
	//
	// 	- **False**: no
	//
	// example:
	//
	// True
	EnableIncrementDataBackup *bool `json:"EnableIncrementDataBackup,omitempty" xml:"EnableIncrementDataBackup,omitempty"`
	// Indicates whether point-in-time recovery (PITR) is enabled for a **MySQL*	- instance. PITR is an upgraded version of log backup. Valid values:
	//
	// - **True**: yes
	//
	// - **False**: no
	//
	// > For more information, see [Configure a point-in-time recovery policy](https://help.aliyun.com/document_detail/2666046.html).
	//
	// example:
	//
	// True
	EnablePitrProtection *bool `json:"EnablePitrProtection,omitempty" xml:"EnablePitrProtection,omitempty"`
	// The retention period for high-frequency backups. This parameter takes effect only when the Engine is MySQL and the sparse retention policy is enabled for a MySQL instance with cloud disks.
	//
	// example:
	//
	// 7
	HighFrequencyBackupRetentionPeriod *int32 `json:"HighFrequencyBackupRetentionPeriod,omitempty" xml:"HighFrequencyBackupRetentionPeriod,omitempty"`
	// Indicates whether binary logs are forcibly deleted when the storage usage of a **MySQL*	- instance exceeds 80% or the remaining storage is less than 5 GB. Valid values:
	//
	// 	- **Disable**: do not delete
	//
	// 	- **Enable**: delete
	//
	// example:
	//
	// Enable
	HighSpaceUsageProtection *string `json:"HighSpaceUsageProtection,omitempty" xml:"HighSpaceUsageProtection,omitempty"`
	// The interval for high-frequency incremental backups. Unit: minutes. Valid values: 60, 120, 240, 360, and 720.
	//
	// example:
	//
	// 120
	IncBackupInterval *int32 `json:"IncBackupInterval,omitempty" xml:"IncBackupInterval,omitempty"`
	// The retention period for incremental backups. This parameter takes effect only when the Engine is MySQL and the sparse retention policy is enabled for a MySQL instance with local disks.
	//
	// example:
	//
	// 7
	IncrementBackupRetentionPeriod *int32 `json:"IncrementBackupRetentionPeriod,omitempty" xml:"IncrementBackupRetentionPeriod,omitempty"`
	// The number of hours for which local log backups are retained for a **MySQL*	- instance.
	//
	// example:
	//
	// 0
	LocalLogRetentionHours *int32 `json:"LocalLogRetentionHours,omitempty" xml:"LocalLogRetentionHours,omitempty"`
	// The maximum storage usage of local binary logs for a **MySQL*	- instance.
	//
	// example:
	//
	// 30
	LocalLogRetentionSpace *string `json:"LocalLogRetentionSpace,omitempty" xml:"LocalLogRetentionSpace,omitempty"`
	// The log backup frequency for an **SQL Server*	- instance. Valid values:
	//
	// 	- **LogInterval**: every 30 minutes
	//
	// 	- Default: the same as the data backup cycle specified by **PreferredBackupPeriod**
	//
	// example:
	//
	// LogInterval
	LogBackupFrequency *string `json:"LogBackupFrequency,omitempty" xml:"LogBackupFrequency,omitempty"`
	// The number of local binary logs retained for a **MySQL*	- instance.
	//
	// example:
	//
	// 60
	LogBackupLocalRetentionNumber *int32 `json:"LogBackupLocalRetentionNumber,omitempty" xml:"LogBackupLocalRetentionNumber,omitempty"`
	// The number of days for which log backups are retained.
	//
	// example:
	//
	// 7
	LogBackupRetentionPeriod *int32 `json:"LogBackupRetentionPeriod,omitempty" xml:"LogBackupRetentionPeriod,omitempty"`
	// The number of days for which point-in-time recovery is available for a **MySQL*	- instance.
	//
	// example:
	//
	// 7
	PitrRetentionPeriod *int32 `json:"PitrRetentionPeriod,omitempty" xml:"PitrRetentionPeriod,omitempty"`
	// The data backup cycle. Separate multiple values with commas (,). Valid values:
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
	// example:
	//
	// Monday,Wednesday,Friday,Sunday
	PreferredBackupPeriod *string `json:"PreferredBackupPeriod,omitempty" xml:"PreferredBackupPeriod,omitempty"`
	// The data backup time. Format: <i>HH:mm</i>Z-<i>HH:mm</i>Z (UTC).
	//
	// example:
	//
	// 15:00Z-16:00Z
	PreferredBackupTime *string `json:"PreferredBackupTime,omitempty" xml:"PreferredBackupTime,omitempty"`
	// The next backup time. Format: <i>yyyy-MM-dd</i>T<i>HH:mm</i>Z (UTC).
	//
	// example:
	//
	// 2018-01-19T15:15Z
	PreferredNextBackupTime *string `json:"PreferredNextBackupTime,omitempty" xml:"PreferredNextBackupTime,omitempty"`
	// The data retention policy for archived backups of a deleted **MySQL*	- instance. Valid values:
	//
	// 	- **None**: do not retain
	//
	// 	- **Lastest**: retain the last one
	//
	// 	- **All**: retain all
	//
	// example:
	//
	// None
	ReleasedKeepPolicy *string `json:"ReleasedKeepPolicy,omitempty" xml:"ReleasedKeepPolicy,omitempty"`
	// The request ID.
	//
	// example:
	//
	// B87E2AB3-B7C9-4394-9160-7F639F732031
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the secondary instance backup option can be modified for an **SQL Server*	- instance. Valid values:
	//
	// - **True**: yes
	//
	// - **False**: no
	//
	// example:
	//
	// False
	SupportModifyBackupPriority *bool `json:"SupportModifyBackupPriority,omitempty" xml:"SupportModifyBackupPriority,omitempty"`
	// The reserved parameter.
	//
	// example:
	//
	// 0
	SupportReleasedKeep *int32 `json:"SupportReleasedKeep,omitempty" xml:"SupportReleasedKeep,omitempty"`
	// Indicates whether snapshot backup is supported for an **SQL Server*	- instance. Valid values:
	//
	// - **1**: yes
	//
	// - **0**: no
	//
	// example:
	//
	// 1
	SupportVolumeShadowCopy *int32 `json:"SupportVolumeShadowCopy,omitempty" xml:"SupportVolumeShadowCopy,omitempty"`
	// Indicates whether the [5-minute log backup feature](https://help.aliyun.com/document_detail/95717.html) is supported for an **SQL Server*	- instance. Valid values:
	//
	// - **0**: not supported
	//
	// - **1**: supported
	//
	// example:
	//
	// 0
	SupportsHighFrequencyBackup *int64 `json:"SupportsHighFrequencyBackup,omitempty" xml:"SupportsHighFrequencyBackup,omitempty"`
}

func (s DescribeBackupPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBody) GetAdvancedBackupPolicyEnabled() *bool {
	return s.AdvancedBackupPolicyEnabled
}

func (s *DescribeBackupPolicyResponseBody) GetAdvancedDataPolicies() *DescribeBackupPolicyResponseBodyAdvancedDataPolicies {
	return s.AdvancedDataPolicies
}

func (s *DescribeBackupPolicyResponseBody) GetAdvancedLogPolicies() *DescribeBackupPolicyResponseBodyAdvancedLogPolicies {
	return s.AdvancedLogPolicies
}

func (s *DescribeBackupPolicyResponseBody) GetArchiveBackupKeepCount() *string {
	return s.ArchiveBackupKeepCount
}

func (s *DescribeBackupPolicyResponseBody) GetArchiveBackupKeepPolicy() *string {
	return s.ArchiveBackupKeepPolicy
}

func (s *DescribeBackupPolicyResponseBody) GetArchiveBackupRetentionPeriod() *string {
	return s.ArchiveBackupRetentionPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetBackupInterval() *string {
	return s.BackupInterval
}

func (s *DescribeBackupPolicyResponseBody) GetBackupLog() *string {
	return s.BackupLog
}

func (s *DescribeBackupPolicyResponseBody) GetBackupMethod() *string {
	return s.BackupMethod
}

func (s *DescribeBackupPolicyResponseBody) GetBackupPriority() *int32 {
	return s.BackupPriority
}

func (s *DescribeBackupPolicyResponseBody) GetBackupRetentionPeriod() *int32 {
	return s.BackupRetentionPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetCategory() *string {
	return s.Category
}

func (s *DescribeBackupPolicyResponseBody) GetCompressType() *string {
	return s.CompressType
}

func (s *DescribeBackupPolicyResponseBody) GetDisablePublicAccess() *bool {
	return s.DisablePublicAccess
}

func (s *DescribeBackupPolicyResponseBody) GetEnableBackupLog() *string {
	return s.EnableBackupLog
}

func (s *DescribeBackupPolicyResponseBody) GetEnableImmutableBackup() *bool {
	return s.EnableImmutableBackup
}

func (s *DescribeBackupPolicyResponseBody) GetEnableIncrementDataBackup() *bool {
	return s.EnableIncrementDataBackup
}

func (s *DescribeBackupPolicyResponseBody) GetEnablePitrProtection() *bool {
	return s.EnablePitrProtection
}

func (s *DescribeBackupPolicyResponseBody) GetHighFrequencyBackupRetentionPeriod() *int32 {
	return s.HighFrequencyBackupRetentionPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetHighSpaceUsageProtection() *string {
	return s.HighSpaceUsageProtection
}

func (s *DescribeBackupPolicyResponseBody) GetIncBackupInterval() *int32 {
	return s.IncBackupInterval
}

func (s *DescribeBackupPolicyResponseBody) GetIncrementBackupRetentionPeriod() *int32 {
	return s.IncrementBackupRetentionPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetLocalLogRetentionHours() *int32 {
	return s.LocalLogRetentionHours
}

func (s *DescribeBackupPolicyResponseBody) GetLocalLogRetentionSpace() *string {
	return s.LocalLogRetentionSpace
}

func (s *DescribeBackupPolicyResponseBody) GetLogBackupFrequency() *string {
	return s.LogBackupFrequency
}

func (s *DescribeBackupPolicyResponseBody) GetLogBackupLocalRetentionNumber() *int32 {
	return s.LogBackupLocalRetentionNumber
}

func (s *DescribeBackupPolicyResponseBody) GetLogBackupRetentionPeriod() *int32 {
	return s.LogBackupRetentionPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetPitrRetentionPeriod() *int32 {
	return s.PitrRetentionPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetPreferredBackupPeriod() *string {
	return s.PreferredBackupPeriod
}

func (s *DescribeBackupPolicyResponseBody) GetPreferredBackupTime() *string {
	return s.PreferredBackupTime
}

func (s *DescribeBackupPolicyResponseBody) GetPreferredNextBackupTime() *string {
	return s.PreferredNextBackupTime
}

func (s *DescribeBackupPolicyResponseBody) GetReleasedKeepPolicy() *string {
	return s.ReleasedKeepPolicy
}

func (s *DescribeBackupPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeBackupPolicyResponseBody) GetSupportModifyBackupPriority() *bool {
	return s.SupportModifyBackupPriority
}

func (s *DescribeBackupPolicyResponseBody) GetSupportReleasedKeep() *int32 {
	return s.SupportReleasedKeep
}

func (s *DescribeBackupPolicyResponseBody) GetSupportVolumeShadowCopy() *int32 {
	return s.SupportVolumeShadowCopy
}

func (s *DescribeBackupPolicyResponseBody) GetSupportsHighFrequencyBackup() *int64 {
	return s.SupportsHighFrequencyBackup
}

func (s *DescribeBackupPolicyResponseBody) SetAdvancedBackupPolicyEnabled(v bool) *DescribeBackupPolicyResponseBody {
	s.AdvancedBackupPolicyEnabled = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetAdvancedDataPolicies(v *DescribeBackupPolicyResponseBodyAdvancedDataPolicies) *DescribeBackupPolicyResponseBody {
	s.AdvancedDataPolicies = v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetAdvancedLogPolicies(v *DescribeBackupPolicyResponseBodyAdvancedLogPolicies) *DescribeBackupPolicyResponseBody {
	s.AdvancedLogPolicies = v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetArchiveBackupKeepCount(v string) *DescribeBackupPolicyResponseBody {
	s.ArchiveBackupKeepCount = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetArchiveBackupKeepPolicy(v string) *DescribeBackupPolicyResponseBody {
	s.ArchiveBackupKeepPolicy = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetArchiveBackupRetentionPeriod(v string) *DescribeBackupPolicyResponseBody {
	s.ArchiveBackupRetentionPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetBackupInterval(v string) *DescribeBackupPolicyResponseBody {
	s.BackupInterval = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetBackupLog(v string) *DescribeBackupPolicyResponseBody {
	s.BackupLog = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetBackupMethod(v string) *DescribeBackupPolicyResponseBody {
	s.BackupMethod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetBackupPriority(v int32) *DescribeBackupPolicyResponseBody {
	s.BackupPriority = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody {
	s.BackupRetentionPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetCategory(v string) *DescribeBackupPolicyResponseBody {
	s.Category = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetCompressType(v string) *DescribeBackupPolicyResponseBody {
	s.CompressType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetDisablePublicAccess(v bool) *DescribeBackupPolicyResponseBody {
	s.DisablePublicAccess = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetEnableBackupLog(v string) *DescribeBackupPolicyResponseBody {
	s.EnableBackupLog = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetEnableImmutableBackup(v bool) *DescribeBackupPolicyResponseBody {
	s.EnableImmutableBackup = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetEnableIncrementDataBackup(v bool) *DescribeBackupPolicyResponseBody {
	s.EnableIncrementDataBackup = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetEnablePitrProtection(v bool) *DescribeBackupPolicyResponseBody {
	s.EnablePitrProtection = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetHighFrequencyBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody {
	s.HighFrequencyBackupRetentionPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetHighSpaceUsageProtection(v string) *DescribeBackupPolicyResponseBody {
	s.HighSpaceUsageProtection = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetIncBackupInterval(v int32) *DescribeBackupPolicyResponseBody {
	s.IncBackupInterval = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetIncrementBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody {
	s.IncrementBackupRetentionPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetLocalLogRetentionHours(v int32) *DescribeBackupPolicyResponseBody {
	s.LocalLogRetentionHours = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetLocalLogRetentionSpace(v string) *DescribeBackupPolicyResponseBody {
	s.LocalLogRetentionSpace = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetLogBackupFrequency(v string) *DescribeBackupPolicyResponseBody {
	s.LogBackupFrequency = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetLogBackupLocalRetentionNumber(v int32) *DescribeBackupPolicyResponseBody {
	s.LogBackupLocalRetentionNumber = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetLogBackupRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody {
	s.LogBackupRetentionPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetPitrRetentionPeriod(v int32) *DescribeBackupPolicyResponseBody {
	s.PitrRetentionPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetPreferredBackupPeriod(v string) *DescribeBackupPolicyResponseBody {
	s.PreferredBackupPeriod = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetPreferredBackupTime(v string) *DescribeBackupPolicyResponseBody {
	s.PreferredBackupTime = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetPreferredNextBackupTime(v string) *DescribeBackupPolicyResponseBody {
	s.PreferredNextBackupTime = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetReleasedKeepPolicy(v string) *DescribeBackupPolicyResponseBody {
	s.ReleasedKeepPolicy = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetRequestId(v string) *DescribeBackupPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetSupportModifyBackupPriority(v bool) *DescribeBackupPolicyResponseBody {
	s.SupportModifyBackupPriority = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetSupportReleasedKeep(v int32) *DescribeBackupPolicyResponseBody {
	s.SupportReleasedKeep = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetSupportVolumeShadowCopy(v int32) *DescribeBackupPolicyResponseBody {
	s.SupportVolumeShadowCopy = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) SetSupportsHighFrequencyBackup(v int64) *DescribeBackupPolicyResponseBody {
	s.SupportsHighFrequencyBackup = &v
	return s
}

func (s *DescribeBackupPolicyResponseBody) Validate() error {
	if s.AdvancedDataPolicies != nil {
		if err := s.AdvancedDataPolicies.Validate(); err != nil {
			return err
		}
	}
	if s.AdvancedLogPolicies != nil {
		if err := s.AdvancedLogPolicies.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeBackupPolicyResponseBodyAdvancedDataPolicies struct {
	AdvancedDataPolicy []*DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy `json:"AdvancedDataPolicy,omitempty" xml:"AdvancedDataPolicy,omitempty" type:"Repeated"`
}

func (s DescribeBackupPolicyResponseBodyAdvancedDataPolicies) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBodyAdvancedDataPolicies) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPolicies) GetAdvancedDataPolicy() []*DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	return s.AdvancedDataPolicy
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPolicies) SetAdvancedDataPolicy(v []*DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) *DescribeBackupPolicyResponseBodyAdvancedDataPolicies {
	s.AdvancedDataPolicy = v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPolicies) Validate() error {
	if s.AdvancedDataPolicy != nil {
		for _, item := range s.AdvancedDataPolicy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy struct {
	ActionType              *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	BakType                 *string `json:"BakType,omitempty" xml:"BakType,omitempty"`
	DestRegion              *string `json:"DestRegion,omitempty" xml:"DestRegion,omitempty"`
	DestType                *string `json:"DestType,omitempty" xml:"DestType,omitempty"`
	FilterKey               *string `json:"FilterKey,omitempty" xml:"FilterKey,omitempty"`
	FilterType              *string `json:"FilterType,omitempty" xml:"FilterType,omitempty"`
	FilterValue             *string `json:"FilterValue,omitempty" xml:"FilterValue,omitempty"`
	OnlyPreserveOneEachDay  *bool   `json:"OnlyPreserveOneEachDay,omitempty" xml:"OnlyPreserveOneEachDay,omitempty"`
	OnlyPreserveOneEachHour *bool   `json:"OnlyPreserveOneEachHour,omitempty" xml:"OnlyPreserveOneEachHour,omitempty"`
	RetentionType           *string `json:"RetentionType,omitempty" xml:"RetentionType,omitempty"`
	RetentionValue          *int32  `json:"RetentionValue,omitempty" xml:"RetentionValue,omitempty"`
	SrcRegion               *string `json:"SrcRegion,omitempty" xml:"SrcRegion,omitempty"`
	SrcType                 *string `json:"SrcType,omitempty" xml:"SrcType,omitempty"`
	StrategyId              *string `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetActionType() *string {
	return s.ActionType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetBakType() *string {
	return s.BakType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetDestRegion() *string {
	return s.DestRegion
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetDestType() *string {
	return s.DestType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetFilterKey() *string {
	return s.FilterKey
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetFilterType() *string {
	return s.FilterType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetFilterValue() *string {
	return s.FilterValue
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetOnlyPreserveOneEachDay() *bool {
	return s.OnlyPreserveOneEachDay
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetOnlyPreserveOneEachHour() *bool {
	return s.OnlyPreserveOneEachHour
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetRetentionType() *string {
	return s.RetentionType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetRetentionValue() *int32 {
	return s.RetentionValue
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetSrcRegion() *string {
	return s.SrcRegion
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetSrcType() *string {
	return s.SrcType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) GetStrategyId() *string {
	return s.StrategyId
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetActionType(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.ActionType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetBakType(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.BakType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetDestRegion(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.DestRegion = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetDestType(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.DestType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetFilterKey(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.FilterKey = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetFilterType(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.FilterType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetFilterValue(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.FilterValue = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetOnlyPreserveOneEachDay(v bool) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.OnlyPreserveOneEachDay = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetOnlyPreserveOneEachHour(v bool) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.OnlyPreserveOneEachHour = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetRetentionType(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.RetentionType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetRetentionValue(v int32) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.RetentionValue = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetSrcRegion(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.SrcRegion = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetSrcType(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.SrcType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) SetStrategyId(v string) *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy {
	s.StrategyId = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedDataPoliciesAdvancedDataPolicy) Validate() error {
	return dara.Validate(s)
}

type DescribeBackupPolicyResponseBodyAdvancedLogPolicies struct {
	AdvancedLogPolicy []*DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy `json:"AdvancedLogPolicy,omitempty" xml:"AdvancedLogPolicy,omitempty" type:"Repeated"`
}

func (s DescribeBackupPolicyResponseBodyAdvancedLogPolicies) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBodyAdvancedLogPolicies) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPolicies) GetAdvancedLogPolicy() []*DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	return s.AdvancedLogPolicy
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPolicies) SetAdvancedLogPolicy(v []*DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) *DescribeBackupPolicyResponseBodyAdvancedLogPolicies {
	s.AdvancedLogPolicy = v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPolicies) Validate() error {
	if s.AdvancedLogPolicy != nil {
		for _, item := range s.AdvancedLogPolicy {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy struct {
	ActionType        *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	DestRegion        *string `json:"DestRegion,omitempty" xml:"DestRegion,omitempty"`
	DestType          *string `json:"DestType,omitempty" xml:"DestType,omitempty"`
	EnableLogBackup   *int32  `json:"EnableLogBackup,omitempty" xml:"EnableLogBackup,omitempty"`
	FilterKey         *string `json:"FilterKey,omitempty" xml:"FilterKey,omitempty"`
	FilterValue       *string `json:"FilterValue,omitempty" xml:"FilterValue,omitempty"`
	LogRetentionType  *string `json:"LogRetentionType,omitempty" xml:"LogRetentionType,omitempty"`
	LogRetentionValue *int32  `json:"LogRetentionValue,omitempty" xml:"LogRetentionValue,omitempty"`
	SrcRegion         *string `json:"SrcRegion,omitempty" xml:"SrcRegion,omitempty"`
	SrcType           *string `json:"SrcType,omitempty" xml:"SrcType,omitempty"`
	StrategyId        *string `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetActionType() *string {
	return s.ActionType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetDestRegion() *string {
	return s.DestRegion
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetDestType() *string {
	return s.DestType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetEnableLogBackup() *int32 {
	return s.EnableLogBackup
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetFilterKey() *string {
	return s.FilterKey
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetFilterValue() *string {
	return s.FilterValue
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetLogRetentionType() *string {
	return s.LogRetentionType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetLogRetentionValue() *int32 {
	return s.LogRetentionValue
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetSrcRegion() *string {
	return s.SrcRegion
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetSrcType() *string {
	return s.SrcType
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) GetStrategyId() *string {
	return s.StrategyId
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetActionType(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.ActionType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetDestRegion(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.DestRegion = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetDestType(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.DestType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetEnableLogBackup(v int32) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.EnableLogBackup = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetFilterKey(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.FilterKey = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetFilterValue(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.FilterValue = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetLogRetentionType(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.LogRetentionType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetLogRetentionValue(v int32) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.LogRetentionValue = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetSrcRegion(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.SrcRegion = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetSrcType(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.SrcType = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) SetStrategyId(v string) *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy {
	s.StrategyId = &v
	return s
}

func (s *DescribeBackupPolicyResponseBodyAdvancedLogPoliciesAdvancedLogPolicy) Validate() error {
	return dara.Validate(s)
}
