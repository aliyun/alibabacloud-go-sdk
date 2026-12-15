// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTableSummary interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *TableSummary
	GetCreatedAt() *int64
	SetDatabaseName(v string) *TableSummary
	GetDatabaseName() *string
	SetGeneratedDate(v string) *TableSummary
	GetGeneratedDate() *string
	SetLastAccessTime(v int64) *TableSummary
	GetLastAccessTime() *int64
	SetLastRequester(v string) *TableSummary
	GetLastRequester() *string
	SetLatestSnapshotDataSizeInBytes(v int64) *TableSummary
	GetLatestSnapshotDataSizeInBytes() *int64
	SetObjTypeArchiveSize(v int64) *TableSummary
	GetObjTypeArchiveSize() *int64
	SetObjTypeColdArchiveSize(v int64) *TableSummary
	GetObjTypeColdArchiveSize() *int64
	SetObjTypeIaSize(v int64) *TableSummary
	GetObjTypeIaSize() *int64
	SetObjTypeStandardSize(v int64) *TableSummary
	GetObjTypeStandardSize() *int64
	SetPartitionCount(v int64) *TableSummary
	GetPartitionCount() *int64
	SetPath(v string) *TableSummary
	GetPath() *string
	SetStorageActionParams(v map[string]*string) *TableSummary
	GetStorageActionParams() map[string]*string
	SetStorageActionTimestamp(v int64) *TableSummary
	GetStorageActionTimestamp() *int64
	SetStorageClass(v string) *TableSummary
	GetStorageClass() *string
	SetTableName(v string) *TableSummary
	GetTableName() *string
	SetTopRequester(v string) *TableSummary
	GetTopRequester() *string
	SetTotalFileAccessNum(v int64) *TableSummary
	GetTotalFileAccessNum() *int64
	SetTotalFileAccessNum30d(v int64) *TableSummary
	GetTotalFileAccessNum30d() *int64
	SetTotalFileAccessNum7d(v int64) *TableSummary
	GetTotalFileAccessNum7d() *int64
	SetTotalFileCount(v int64) *TableSummary
	GetTotalFileCount() *int64
	SetTotalFileSizeInBytes(v int64) *TableSummary
	GetTotalFileSizeInBytes() *int64
	SetTotalMetaFileCount(v int64) *TableSummary
	GetTotalMetaFileCount() *int64
	SetTotalMetaSizeInBytes(v int64) *TableSummary
	GetTotalMetaSizeInBytes() *int64
	SetUnaccessedStdIaPartitionCount180d(v int64) *TableSummary
	GetUnaccessedStdIaPartitionCount180d() *int64
	SetUnaccessedStdPartitionCount30d(v int64) *TableSummary
	GetUnaccessedStdPartitionCount30d() *int64
	SetUpdatedAt(v int64) *TableSummary
	GetUpdatedAt() *int64
}

type TableSummary struct {
	// The table creation time.
	//
	// example:
	//
	// 1744970111419
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The database name.
	//
	// example:
	//
	// default
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// The update date of the storage overview data.
	//
	// example:
	//
	// 2025-06-01
	GeneratedDate *string `json:"generatedDate,omitempty" xml:"generatedDate,omitempty"`
	// The last data access time of the table.
	//
	// example:
	//
	// 1744970111419
	LastAccessTime *int64 `json:"lastAccessTime,omitempty" xml:"lastAccessTime,omitempty"`
	// The last requester.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	LastRequester *string `json:"lastRequester,omitempty" xml:"lastRequester,omitempty"`
	// The storage size of the latest snapshot, in bytes.
	//
	// example:
	//
	// 1024
	LatestSnapshotDataSizeInBytes *int64 `json:"latestSnapshotDataSizeInBytes,omitempty" xml:"latestSnapshotDataSizeInBytes,omitempty"`
	// The storage size of archived data files.
	//
	// example:
	//
	// 10240
	ObjTypeArchiveSize *int64 `json:"objTypeArchiveSize,omitempty" xml:"objTypeArchiveSize,omitempty"`
	// The storage size of cold archive data files.
	//
	// example:
	//
	// 10240
	ObjTypeColdArchiveSize *int64 `json:"objTypeColdArchiveSize,omitempty" xml:"objTypeColdArchiveSize,omitempty"`
	// The storage size of infrequently accessed data files.
	//
	// example:
	//
	// 10240
	ObjTypeIaSize *int64 `json:"objTypeIaSize,omitempty" xml:"objTypeIaSize,omitempty"`
	// The storage size of standard data files.
	//
	// example:
	//
	// 10240
	ObjTypeStandardSize *int64 `json:"objTypeStandardSize,omitempty" xml:"objTypeStandardSize,omitempty"`
	// The total number of partitions.
	//
	// example:
	//
	// 10
	PartitionCount *int64 `json:"partitionCount,omitempty" xml:"partitionCount,omitempty"`
	// The storage location.
	//
	// example:
	//
	// oss://clg-xxxx/db-xxxx/tbl-xxxx
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The storage action parameters.
	//
	// example:
	//
	// {"storage-lifecycle.restore-state.duration-day":"1"}
	StorageActionParams map[string]*string `json:"storageActionParams,omitempty" xml:"storageActionParams,omitempty"`
	// The storage class conversion time.
	//
	// example:
	//
	// 1767491579459
	StorageActionTimestamp *int64 `json:"storageActionTimestamp,omitempty" xml:"storageActionTimestamp,omitempty"`
	// The storage class.
	//
	// example:
	//
	// STANDARD
	StorageClass *string `json:"storageClass,omitempty" xml:"storageClass,omitempty"`
	// The table name.
	//
	// example:
	//
	// table1
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
	// The top requester of the day.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	TopRequester *string `json:"topRequester,omitempty" xml:"topRequester,omitempty"`
	// The total number of file accesses.
	//
	// example:
	//
	// 10
	TotalFileAccessNum *int64 `json:"totalFileAccessNum,omitempty" xml:"totalFileAccessNum,omitempty"`
	// The total number of file accesses in the last 7 days.
	//
	// example:
	//
	// 100
	TotalFileAccessNum30d *int64 `json:"totalFileAccessNum30d,omitempty" xml:"totalFileAccessNum30d,omitempty"`
	// The total number of file accesses in the last 30 days.
	//
	// example:
	//
	// 30
	TotalFileAccessNum7d *int64 `json:"totalFileAccessNum7d,omitempty" xml:"totalFileAccessNum7d,omitempty"`
	// The total number of table files.
	//
	// example:
	//
	// 100
	TotalFileCount *int64 `json:"totalFileCount,omitempty" xml:"totalFileCount,omitempty"`
	// The storage capacity of the table, in bytes.
	//
	// example:
	//
	// 1024
	TotalFileSizeInBytes *int64 `json:"totalFileSizeInBytes,omitempty" xml:"totalFileSizeInBytes,omitempty"`
	// The number of metadata files.
	//
	// example:
	//
	// 10
	TotalMetaFileCount *int64 `json:"totalMetaFileCount,omitempty" xml:"totalMetaFileCount,omitempty"`
	// The storage size of metadata files.
	//
	// example:
	//
	// 10240
	TotalMetaSizeInBytes *int64 `json:"totalMetaSizeInBytes,omitempty" xml:"totalMetaSizeInBytes,omitempty"`
	// The number of standard or infrequently accessed partitions that have not been accessed in the last 180 days.
	//
	// example:
	//
	// 0
	UnaccessedStdIaPartitionCount180d *int64 `json:"unaccessedStdIaPartitionCount180d,omitempty" xml:"unaccessedStdIaPartitionCount180d,omitempty"`
	// The number of standard storage partitions that have not been accessed in the last 30 days.
	//
	// example:
	//
	// 1
	UnaccessedStdPartitionCount30d *int64 `json:"unaccessedStdPartitionCount30d,omitempty" xml:"unaccessedStdPartitionCount30d,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1764555981383
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s TableSummary) String() string {
	return dara.Prettify(s)
}

func (s TableSummary) GoString() string {
	return s.String()
}

func (s *TableSummary) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *TableSummary) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *TableSummary) GetGeneratedDate() *string {
	return s.GeneratedDate
}

func (s *TableSummary) GetLastAccessTime() *int64 {
	return s.LastAccessTime
}

func (s *TableSummary) GetLastRequester() *string {
	return s.LastRequester
}

func (s *TableSummary) GetLatestSnapshotDataSizeInBytes() *int64 {
	return s.LatestSnapshotDataSizeInBytes
}

func (s *TableSummary) GetObjTypeArchiveSize() *int64 {
	return s.ObjTypeArchiveSize
}

func (s *TableSummary) GetObjTypeColdArchiveSize() *int64 {
	return s.ObjTypeColdArchiveSize
}

func (s *TableSummary) GetObjTypeIaSize() *int64 {
	return s.ObjTypeIaSize
}

func (s *TableSummary) GetObjTypeStandardSize() *int64 {
	return s.ObjTypeStandardSize
}

func (s *TableSummary) GetPartitionCount() *int64 {
	return s.PartitionCount
}

func (s *TableSummary) GetPath() *string {
	return s.Path
}

func (s *TableSummary) GetStorageActionParams() map[string]*string {
	return s.StorageActionParams
}

func (s *TableSummary) GetStorageActionTimestamp() *int64 {
	return s.StorageActionTimestamp
}

func (s *TableSummary) GetStorageClass() *string {
	return s.StorageClass
}

func (s *TableSummary) GetTableName() *string {
	return s.TableName
}

func (s *TableSummary) GetTopRequester() *string {
	return s.TopRequester
}

func (s *TableSummary) GetTotalFileAccessNum() *int64 {
	return s.TotalFileAccessNum
}

func (s *TableSummary) GetTotalFileAccessNum30d() *int64 {
	return s.TotalFileAccessNum30d
}

func (s *TableSummary) GetTotalFileAccessNum7d() *int64 {
	return s.TotalFileAccessNum7d
}

func (s *TableSummary) GetTotalFileCount() *int64 {
	return s.TotalFileCount
}

func (s *TableSummary) GetTotalFileSizeInBytes() *int64 {
	return s.TotalFileSizeInBytes
}

func (s *TableSummary) GetTotalMetaFileCount() *int64 {
	return s.TotalMetaFileCount
}

func (s *TableSummary) GetTotalMetaSizeInBytes() *int64 {
	return s.TotalMetaSizeInBytes
}

func (s *TableSummary) GetUnaccessedStdIaPartitionCount180d() *int64 {
	return s.UnaccessedStdIaPartitionCount180d
}

func (s *TableSummary) GetUnaccessedStdPartitionCount30d() *int64 {
	return s.UnaccessedStdPartitionCount30d
}

func (s *TableSummary) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *TableSummary) SetCreatedAt(v int64) *TableSummary {
	s.CreatedAt = &v
	return s
}

func (s *TableSummary) SetDatabaseName(v string) *TableSummary {
	s.DatabaseName = &v
	return s
}

func (s *TableSummary) SetGeneratedDate(v string) *TableSummary {
	s.GeneratedDate = &v
	return s
}

func (s *TableSummary) SetLastAccessTime(v int64) *TableSummary {
	s.LastAccessTime = &v
	return s
}

func (s *TableSummary) SetLastRequester(v string) *TableSummary {
	s.LastRequester = &v
	return s
}

func (s *TableSummary) SetLatestSnapshotDataSizeInBytes(v int64) *TableSummary {
	s.LatestSnapshotDataSizeInBytes = &v
	return s
}

func (s *TableSummary) SetObjTypeArchiveSize(v int64) *TableSummary {
	s.ObjTypeArchiveSize = &v
	return s
}

func (s *TableSummary) SetObjTypeColdArchiveSize(v int64) *TableSummary {
	s.ObjTypeColdArchiveSize = &v
	return s
}

func (s *TableSummary) SetObjTypeIaSize(v int64) *TableSummary {
	s.ObjTypeIaSize = &v
	return s
}

func (s *TableSummary) SetObjTypeStandardSize(v int64) *TableSummary {
	s.ObjTypeStandardSize = &v
	return s
}

func (s *TableSummary) SetPartitionCount(v int64) *TableSummary {
	s.PartitionCount = &v
	return s
}

func (s *TableSummary) SetPath(v string) *TableSummary {
	s.Path = &v
	return s
}

func (s *TableSummary) SetStorageActionParams(v map[string]*string) *TableSummary {
	s.StorageActionParams = v
	return s
}

func (s *TableSummary) SetStorageActionTimestamp(v int64) *TableSummary {
	s.StorageActionTimestamp = &v
	return s
}

func (s *TableSummary) SetStorageClass(v string) *TableSummary {
	s.StorageClass = &v
	return s
}

func (s *TableSummary) SetTableName(v string) *TableSummary {
	s.TableName = &v
	return s
}

func (s *TableSummary) SetTopRequester(v string) *TableSummary {
	s.TopRequester = &v
	return s
}

func (s *TableSummary) SetTotalFileAccessNum(v int64) *TableSummary {
	s.TotalFileAccessNum = &v
	return s
}

func (s *TableSummary) SetTotalFileAccessNum30d(v int64) *TableSummary {
	s.TotalFileAccessNum30d = &v
	return s
}

func (s *TableSummary) SetTotalFileAccessNum7d(v int64) *TableSummary {
	s.TotalFileAccessNum7d = &v
	return s
}

func (s *TableSummary) SetTotalFileCount(v int64) *TableSummary {
	s.TotalFileCount = &v
	return s
}

func (s *TableSummary) SetTotalFileSizeInBytes(v int64) *TableSummary {
	s.TotalFileSizeInBytes = &v
	return s
}

func (s *TableSummary) SetTotalMetaFileCount(v int64) *TableSummary {
	s.TotalMetaFileCount = &v
	return s
}

func (s *TableSummary) SetTotalMetaSizeInBytes(v int64) *TableSummary {
	s.TotalMetaSizeInBytes = &v
	return s
}

func (s *TableSummary) SetUnaccessedStdIaPartitionCount180d(v int64) *TableSummary {
	s.UnaccessedStdIaPartitionCount180d = &v
	return s
}

func (s *TableSummary) SetUnaccessedStdPartitionCount30d(v int64) *TableSummary {
	s.UnaccessedStdPartitionCount30d = &v
	return s
}

func (s *TableSummary) SetUpdatedAt(v int64) *TableSummary {
	s.UpdatedAt = &v
	return s
}

func (s *TableSummary) Validate() error {
	return dara.Validate(s)
}
