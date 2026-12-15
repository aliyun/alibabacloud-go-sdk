// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPartitionSummary interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *PartitionSummary
	GetCreatedAt() *int64
	SetDatabaseName(v string) *PartitionSummary
	GetDatabaseName() *string
	SetLastAccessTime(v int64) *PartitionSummary
	GetLastAccessTime() *int64
	SetLastRequester(v string) *PartitionSummary
	GetLastRequester() *string
	SetPartitionName(v string) *PartitionSummary
	GetPartitionName() *string
	SetStorageActionParams(v map[string]*string) *PartitionSummary
	GetStorageActionParams() map[string]*string
	SetStorageActionTimestamp(v int64) *PartitionSummary
	GetStorageActionTimestamp() *int64
	SetStorageClass(v string) *PartitionSummary
	GetStorageClass() *string
	SetTableName(v string) *PartitionSummary
	GetTableName() *string
	SetTopRequester(v string) *PartitionSummary
	GetTopRequester() *string
	SetTotalFileAccessNum(v int64) *PartitionSummary
	GetTotalFileAccessNum() *int64
	SetTotalFileAccessNum30d(v int64) *PartitionSummary
	GetTotalFileAccessNum30d() *int64
	SetTotalFileAccessNum7d(v int64) *PartitionSummary
	GetTotalFileAccessNum7d() *int64
	SetTotalFileCount(v int64) *PartitionSummary
	GetTotalFileCount() *int64
	SetTotalFileSizeInBytes(v int64) *PartitionSummary
	GetTotalFileSizeInBytes() *int64
	SetUpdatedAt(v int64) *PartitionSummary
	GetUpdatedAt() *int64
}

type PartitionSummary struct {
	// The creation time of the partition.
	//
	// example:
	//
	// 1744970111419
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The name of the database.
	//
	// example:
	//
	// default
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// The time when the data was last accessed.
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
	// The name of the partition.
	//
	// example:
	//
	// hh=18
	PartitionName *string `json:"partitionName,omitempty" xml:"partitionName,omitempty"`
	// The storage action parameters.
	//
	// example:
	//
	// {"storage-lifecycle.restore-state.duration-day":"1"}
	StorageActionParams map[string]*string `json:"storageActionParams,omitempty" xml:"storageActionParams,omitempty"`
	// The time when the storage class was changed.
	//
	// example:
	//
	// 1764556155852
	StorageActionTimestamp *int64 `json:"storageActionTimestamp,omitempty" xml:"storageActionTimestamp,omitempty"`
	// The storage class.
	//
	// example:
	//
	// STANDARD
	StorageClass *string `json:"storageClass,omitempty" xml:"storageClass,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// table_name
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
	// The total number of file accesses in the last 30 days.
	//
	// example:
	//
	// 100
	TotalFileAccessNum30d *int64 `json:"totalFileAccessNum30d,omitempty" xml:"totalFileAccessNum30d,omitempty"`
	// The total number of file accesses in the last 7 days.
	//
	// example:
	//
	// 70
	TotalFileAccessNum7d *int64 `json:"totalFileAccessNum7d,omitempty" xml:"totalFileAccessNum7d,omitempty"`
	// The total number of files.
	//
	// example:
	//
	// 2
	TotalFileCount *int64 `json:"totalFileCount,omitempty" xml:"totalFileCount,omitempty"`
	// The storage capacity in bytes.
	//
	// example:
	//
	// 2048
	TotalFileSizeInBytes *int64 `json:"totalFileSizeInBytes,omitempty" xml:"totalFileSizeInBytes,omitempty"`
	// The last update time.
	//
	// example:
	//
	// 1744970111419
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s PartitionSummary) String() string {
	return dara.Prettify(s)
}

func (s PartitionSummary) GoString() string {
	return s.String()
}

func (s *PartitionSummary) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *PartitionSummary) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *PartitionSummary) GetLastAccessTime() *int64 {
	return s.LastAccessTime
}

func (s *PartitionSummary) GetLastRequester() *string {
	return s.LastRequester
}

func (s *PartitionSummary) GetPartitionName() *string {
	return s.PartitionName
}

func (s *PartitionSummary) GetStorageActionParams() map[string]*string {
	return s.StorageActionParams
}

func (s *PartitionSummary) GetStorageActionTimestamp() *int64 {
	return s.StorageActionTimestamp
}

func (s *PartitionSummary) GetStorageClass() *string {
	return s.StorageClass
}

func (s *PartitionSummary) GetTableName() *string {
	return s.TableName
}

func (s *PartitionSummary) GetTopRequester() *string {
	return s.TopRequester
}

func (s *PartitionSummary) GetTotalFileAccessNum() *int64 {
	return s.TotalFileAccessNum
}

func (s *PartitionSummary) GetTotalFileAccessNum30d() *int64 {
	return s.TotalFileAccessNum30d
}

func (s *PartitionSummary) GetTotalFileAccessNum7d() *int64 {
	return s.TotalFileAccessNum7d
}

func (s *PartitionSummary) GetTotalFileCount() *int64 {
	return s.TotalFileCount
}

func (s *PartitionSummary) GetTotalFileSizeInBytes() *int64 {
	return s.TotalFileSizeInBytes
}

func (s *PartitionSummary) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *PartitionSummary) SetCreatedAt(v int64) *PartitionSummary {
	s.CreatedAt = &v
	return s
}

func (s *PartitionSummary) SetDatabaseName(v string) *PartitionSummary {
	s.DatabaseName = &v
	return s
}

func (s *PartitionSummary) SetLastAccessTime(v int64) *PartitionSummary {
	s.LastAccessTime = &v
	return s
}

func (s *PartitionSummary) SetLastRequester(v string) *PartitionSummary {
	s.LastRequester = &v
	return s
}

func (s *PartitionSummary) SetPartitionName(v string) *PartitionSummary {
	s.PartitionName = &v
	return s
}

func (s *PartitionSummary) SetStorageActionParams(v map[string]*string) *PartitionSummary {
	s.StorageActionParams = v
	return s
}

func (s *PartitionSummary) SetStorageActionTimestamp(v int64) *PartitionSummary {
	s.StorageActionTimestamp = &v
	return s
}

func (s *PartitionSummary) SetStorageClass(v string) *PartitionSummary {
	s.StorageClass = &v
	return s
}

func (s *PartitionSummary) SetTableName(v string) *PartitionSummary {
	s.TableName = &v
	return s
}

func (s *PartitionSummary) SetTopRequester(v string) *PartitionSummary {
	s.TopRequester = &v
	return s
}

func (s *PartitionSummary) SetTotalFileAccessNum(v int64) *PartitionSummary {
	s.TotalFileAccessNum = &v
	return s
}

func (s *PartitionSummary) SetTotalFileAccessNum30d(v int64) *PartitionSummary {
	s.TotalFileAccessNum30d = &v
	return s
}

func (s *PartitionSummary) SetTotalFileAccessNum7d(v int64) *PartitionSummary {
	s.TotalFileAccessNum7d = &v
	return s
}

func (s *PartitionSummary) SetTotalFileCount(v int64) *PartitionSummary {
	s.TotalFileCount = &v
	return s
}

func (s *PartitionSummary) SetTotalFileSizeInBytes(v int64) *PartitionSummary {
	s.TotalFileSizeInBytes = &v
	return s
}

func (s *PartitionSummary) SetUpdatedAt(v int64) *PartitionSummary {
	s.UpdatedAt = &v
	return s
}

func (s *PartitionSummary) Validate() error {
	return dara.Validate(s)
}
