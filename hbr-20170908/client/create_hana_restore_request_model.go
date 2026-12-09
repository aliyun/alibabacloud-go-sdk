// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateHanaRestoreRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupId(v int64) *CreateHanaRestoreRequest
	GetBackupId() *int64
	SetBackupPrefix(v string) *CreateHanaRestoreRequest
	GetBackupPrefix() *string
	SetCheckAccess(v bool) *CreateHanaRestoreRequest
	GetCheckAccess() *bool
	SetClearLog(v bool) *CreateHanaRestoreRequest
	GetClearLog() *bool
	SetClusterId(v string) *CreateHanaRestoreRequest
	GetClusterId() *string
	SetDatabaseName(v string) *CreateHanaRestoreRequest
	GetDatabaseName() *string
	SetLogPosition(v int64) *CreateHanaRestoreRequest
	GetLogPosition() *int64
	SetMasterClientId(v string) *CreateHanaRestoreRequest
	GetMasterClientId() *string
	SetMode(v string) *CreateHanaRestoreRequest
	GetMode() *string
	SetRecoveryPointInTime(v int64) *CreateHanaRestoreRequest
	GetRecoveryPointInTime() *int64
	SetSidAdmin(v string) *CreateHanaRestoreRequest
	GetSidAdmin() *string
	SetSource(v string) *CreateHanaRestoreRequest
	GetSource() *string
	SetSourceClusterId(v string) *CreateHanaRestoreRequest
	GetSourceClusterId() *string
	SetSystemCopy(v bool) *CreateHanaRestoreRequest
	GetSystemCopy() *bool
	SetUseCatalog(v bool) *CreateHanaRestoreRequest
	GetUseCatalog() *bool
	SetUseDelta(v bool) *CreateHanaRestoreRequest
	GetUseDelta() *bool
	SetVaultId(v string) *CreateHanaRestoreRequest
	GetVaultId() *string
	SetVolumeId(v int32) *CreateHanaRestoreRequest
	GetVolumeId() *int32
}

type CreateHanaRestoreRequest struct {
	// The ID of the backup.
	//
	// example:
	//
	// 1645628400235
	BackupId *int64 `json:"BackupId,omitempty" xml:"BackupId,omitempty"`
	// The backup prefix.
	//
	// This parameter is required.
	//
	// example:
	//
	// COMPLETE_DATA_BACKUP_2022_05_02_15_39
	BackupPrefix *string `json:"BackupPrefix,omitempty" xml:"BackupPrefix,omitempty"`
	// Specifies whether to check the availability of differential and log backups. If you enable this option, the system checks whether the required differential and log backups are available at the beginning of the restore job. If a differential or log backup is missing, the restore job stops before any data is changed.
	//
	// example:
	//
	// false
	CheckAccess *bool `json:"CheckAccess,omitempty" xml:"CheckAccess,omitempty"`
	// Specifies whether to initialize the log area. If you do not want to restore the log segments that reside in the log area, set this parameter to false. After the restore job is complete, log entries are deleted from the log area.
	//
	// example:
	//
	// false
	ClearLog *bool `json:"ClearLog,omitempty" xml:"ClearLog,omitempty"`
	// The instance ID of the SAP HANA instance to be recovered.
	//
	// This parameter is required.
	//
	// example:
	//
	// cl-000fbrs5******ka9w
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The name of the database to be restored.
	//
	// This parameter is required.
	//
	// example:
	//
	// TS2
	DatabaseName *string `json:"DatabaseName,omitempty" xml:"DatabaseName,omitempty"`
	// The log position. This parameter is valid only when the Mode parameter is set to **RECOVERY_TO_LOG_POSITION**.
	//
	// example:
	//
	// 0
	LogPosition *int64 `json:"LogPosition,omitempty" xml:"LogPosition,omitempty"`
	// The client ID of the primary HANA node.
	//
	// example:
	//
	// c-000ii8tzv**********
	MasterClientId *string `json:"MasterClientId,omitempty" xml:"MasterClientId,omitempty"`
	// The restore mode. Valid values:
	//
	// - **RECOVERY_TO_MOST_RECENT**: Most recent time. Restores the database to the most recent available state from backups.
	//
	// - **RECOVERY_TO_POINT_IN_TIME**: Point in time. Restores the database to a specific point in time.
	//
	// - **RECOVERY_TO_SPECIFIC_BACKUP**: Specific backup. Restores the database to a specific database backup.
	//
	// - **RECOVERY_TO_LOG_POSITION**: Log position. Restores the database to a specific log position.
	//
	// This parameter is required.
	//
	// example:
	//
	// RECOVERY_TO_POINT_IN_TIME
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The point in time to which you want to restore the database. This parameter is valid only when the Mode parameter is set to **RECOVERY_TO_POINT_IN_TIME**. The system restores the database to the state closest to this time.
	//
	// example:
	//
	// 1635315505
	RecoveryPointInTime *int64 `json:"RecoveryPointInTime,omitempty" xml:"RecoveryPointInTime,omitempty"`
	// The SIDAdmin account, which is a system account created by SAP HANA.
	//
	// example:
	//
	// DB
	SidAdmin *string `json:"SidAdmin,omitempty" xml:"SidAdmin,omitempty"`
	// The name of the source system. This parameter specifies the name of the source database to be restored. The format is `Source database name@SID`.
	//
	// example:
	//
	// HNP@HNP
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The source SAP HANA instance ID.
	//
	// example:
	//
	// cl-000ii8tzv******xm0t
	SourceClusterId *string `json:"SourceClusterId,omitempty" xml:"SourceClusterId,omitempty"`
	// Specifies whether to perform a cross-instance restore.
	//
	// example:
	//
	// false
	SystemCopy *bool `json:"SystemCopy,omitempty" xml:"SystemCopy,omitempty"`
	// Specifies whether to search for backups from the catalog. This parameter is valid only when the Mode parameter is set to **RECOVERY_TO_SPECIFIC_BACKUP**. If you do not use the catalog, you must specify a backup prefix. Cloud Backup restores the database based on the backup prefix.
	//
	// example:
	//
	// false
	UseCatalog *bool `json:"UseCatalog,omitempty" xml:"UseCatalog,omitempty"`
	// Specifies whether to use differential backups. Select this option if you want to use differential or incremental backups for the restore job. If you choose to perform the restore job without using differential or incremental backups, log backups are used.
	//
	// example:
	//
	// true
	UseDelta *bool `json:"UseDelta,omitempty" xml:"UseDelta,omitempty"`
	// The ID of the backup vault.
	//
	// example:
	//
	// v-000************yqr
	VaultId *string `json:"VaultId,omitempty" xml:"VaultId,omitempty"`
	// The ID of the volume to be restored. This parameter is valid only when the Mode parameter is set to **RECOVERY_TO_LOG_POSITION**.
	//
	// example:
	//
	// 0
	VolumeId *int32 `json:"VolumeId,omitempty" xml:"VolumeId,omitempty"`
}

func (s CreateHanaRestoreRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateHanaRestoreRequest) GoString() string {
	return s.String()
}

func (s *CreateHanaRestoreRequest) GetBackupId() *int64 {
	return s.BackupId
}

func (s *CreateHanaRestoreRequest) GetBackupPrefix() *string {
	return s.BackupPrefix
}

func (s *CreateHanaRestoreRequest) GetCheckAccess() *bool {
	return s.CheckAccess
}

func (s *CreateHanaRestoreRequest) GetClearLog() *bool {
	return s.ClearLog
}

func (s *CreateHanaRestoreRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateHanaRestoreRequest) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *CreateHanaRestoreRequest) GetLogPosition() *int64 {
	return s.LogPosition
}

func (s *CreateHanaRestoreRequest) GetMasterClientId() *string {
	return s.MasterClientId
}

func (s *CreateHanaRestoreRequest) GetMode() *string {
	return s.Mode
}

func (s *CreateHanaRestoreRequest) GetRecoveryPointInTime() *int64 {
	return s.RecoveryPointInTime
}

func (s *CreateHanaRestoreRequest) GetSidAdmin() *string {
	return s.SidAdmin
}

func (s *CreateHanaRestoreRequest) GetSource() *string {
	return s.Source
}

func (s *CreateHanaRestoreRequest) GetSourceClusterId() *string {
	return s.SourceClusterId
}

func (s *CreateHanaRestoreRequest) GetSystemCopy() *bool {
	return s.SystemCopy
}

func (s *CreateHanaRestoreRequest) GetUseCatalog() *bool {
	return s.UseCatalog
}

func (s *CreateHanaRestoreRequest) GetUseDelta() *bool {
	return s.UseDelta
}

func (s *CreateHanaRestoreRequest) GetVaultId() *string {
	return s.VaultId
}

func (s *CreateHanaRestoreRequest) GetVolumeId() *int32 {
	return s.VolumeId
}

func (s *CreateHanaRestoreRequest) SetBackupId(v int64) *CreateHanaRestoreRequest {
	s.BackupId = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetBackupPrefix(v string) *CreateHanaRestoreRequest {
	s.BackupPrefix = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetCheckAccess(v bool) *CreateHanaRestoreRequest {
	s.CheckAccess = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetClearLog(v bool) *CreateHanaRestoreRequest {
	s.ClearLog = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetClusterId(v string) *CreateHanaRestoreRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetDatabaseName(v string) *CreateHanaRestoreRequest {
	s.DatabaseName = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetLogPosition(v int64) *CreateHanaRestoreRequest {
	s.LogPosition = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetMasterClientId(v string) *CreateHanaRestoreRequest {
	s.MasterClientId = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetMode(v string) *CreateHanaRestoreRequest {
	s.Mode = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetRecoveryPointInTime(v int64) *CreateHanaRestoreRequest {
	s.RecoveryPointInTime = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetSidAdmin(v string) *CreateHanaRestoreRequest {
	s.SidAdmin = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetSource(v string) *CreateHanaRestoreRequest {
	s.Source = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetSourceClusterId(v string) *CreateHanaRestoreRequest {
	s.SourceClusterId = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetSystemCopy(v bool) *CreateHanaRestoreRequest {
	s.SystemCopy = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetUseCatalog(v bool) *CreateHanaRestoreRequest {
	s.UseCatalog = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetUseDelta(v bool) *CreateHanaRestoreRequest {
	s.UseDelta = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetVaultId(v string) *CreateHanaRestoreRequest {
	s.VaultId = &v
	return s
}

func (s *CreateHanaRestoreRequest) SetVolumeId(v int32) *CreateHanaRestoreRequest {
	s.VolumeId = &v
	return s
}

func (s *CreateHanaRestoreRequest) Validate() error {
	return dara.Validate(s)
}
