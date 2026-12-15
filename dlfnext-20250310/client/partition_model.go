// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPartition interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *Partition
	GetCreatedAt() *int64
	SetCreatedBy(v string) *Partition
	GetCreatedBy() *string
	SetDone(v bool) *Partition
	GetDone() *bool
	SetFileCount(v int64) *Partition
	GetFileCount() *int64
	SetFileSizeInBytes(v int64) *Partition
	GetFileSizeInBytes() *int64
	SetLastFileCreationTime(v int64) *Partition
	GetLastFileCreationTime() *int64
	SetOptions(v map[string]*string) *Partition
	GetOptions() map[string]*string
	SetRecordCount(v int64) *Partition
	GetRecordCount() *int64
	SetSpec(v map[string]interface{}) *Partition
	GetSpec() map[string]interface{}
	SetStorageAction(v string) *Partition
	GetStorageAction() *string
	SetStorageActionParams(v map[string]*string) *Partition
	GetStorageActionParams() map[string]*string
	SetStorageActionTimestamp(v int64) *Partition
	GetStorageActionTimestamp() *int64
	SetStorageClass(v string) *Partition
	GetStorageClass() *string
	SetStorageRefreshStatus(v string) *Partition
	GetStorageRefreshStatus() *string
	SetTotalBuckets(v int32) *Partition
	GetTotalBuckets() *int32
	SetUpdatedAt(v int64) *Partition
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *Partition
	GetUpdatedBy() *string
}

type Partition struct {
	// The creation time.
	//
	// example:
	//
	// 1747120676378
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The creator.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// Indicates whether the marking is completed.
	//
	// example:
	//
	// true
	Done *bool `json:"done,omitempty" xml:"done,omitempty"`
	// The number of files.
	//
	// example:
	//
	// 1
	FileCount *int64 `json:"fileCount,omitempty" xml:"fileCount,omitempty"`
	// The file size.
	//
	// example:
	//
	// 1
	FileSizeInBytes *int64 `json:"fileSizeInBytes,omitempty" xml:"fileSizeInBytes,omitempty"`
	// The latest file creation time.
	//
	// example:
	//
	// 1741701564261
	LastFileCreationTime *int64 `json:"lastFileCreationTime,omitempty" xml:"lastFileCreationTime,omitempty"`
	// The extended options.
	//
	// example:
	//
	// {}
	Options map[string]*string `json:"options,omitempty" xml:"options,omitempty"`
	// The number of records.
	//
	// example:
	//
	// 1
	RecordCount *int64 `json:"recordCount,omitempty" xml:"recordCount,omitempty"`
	// The key-value pairs of partition values.
	//
	// example:
	//
	// {"year":"2025"}
	Spec map[string]interface{} `json:"spec,omitempty" xml:"spec,omitempty"`
	// The storage class transition status.
	//
	// example:
	//
	// COMPLETE
	StorageAction *string `json:"storageAction,omitempty" xml:"storageAction,omitempty"`
	// The storage action parameters.
	//
	// example:
	//
	// {"storage-lifecycle.restore-state.duration-day":"1"}
	StorageActionParams map[string]*string `json:"storageActionParams,omitempty" xml:"storageActionParams,omitempty"`
	// The storage class transition time.
	//
	// example:
	//
	// 1758189669915
	StorageActionTimestamp *int64 `json:"storageActionTimestamp,omitempty" xml:"storageActionTimestamp,omitempty"`
	// The storage class.
	//
	// example:
	//
	// STANDARD
	StorageClass *string `json:"storageClass,omitempty" xml:"storageClass,omitempty"`
	// The storage class refresh status.
	//
	// example:
	//
	// CONFIRMED
	StorageRefreshStatus *string `json:"storageRefreshStatus,omitempty" xml:"storageRefreshStatus,omitempty"`
	// The total number of buckets.
	//
	// example:
	//
	// 1
	TotalBuckets *int32 `json:"totalBuckets,omitempty" xml:"totalBuckets,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1744970111419
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The updater.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
}

func (s Partition) String() string {
	return dara.Prettify(s)
}

func (s Partition) GoString() string {
	return s.String()
}

func (s *Partition) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *Partition) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *Partition) GetDone() *bool {
	return s.Done
}

func (s *Partition) GetFileCount() *int64 {
	return s.FileCount
}

func (s *Partition) GetFileSizeInBytes() *int64 {
	return s.FileSizeInBytes
}

func (s *Partition) GetLastFileCreationTime() *int64 {
	return s.LastFileCreationTime
}

func (s *Partition) GetOptions() map[string]*string {
	return s.Options
}

func (s *Partition) GetRecordCount() *int64 {
	return s.RecordCount
}

func (s *Partition) GetSpec() map[string]interface{} {
	return s.Spec
}

func (s *Partition) GetStorageAction() *string {
	return s.StorageAction
}

func (s *Partition) GetStorageActionParams() map[string]*string {
	return s.StorageActionParams
}

func (s *Partition) GetStorageActionTimestamp() *int64 {
	return s.StorageActionTimestamp
}

func (s *Partition) GetStorageClass() *string {
	return s.StorageClass
}

func (s *Partition) GetStorageRefreshStatus() *string {
	return s.StorageRefreshStatus
}

func (s *Partition) GetTotalBuckets() *int32 {
	return s.TotalBuckets
}

func (s *Partition) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *Partition) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *Partition) SetCreatedAt(v int64) *Partition {
	s.CreatedAt = &v
	return s
}

func (s *Partition) SetCreatedBy(v string) *Partition {
	s.CreatedBy = &v
	return s
}

func (s *Partition) SetDone(v bool) *Partition {
	s.Done = &v
	return s
}

func (s *Partition) SetFileCount(v int64) *Partition {
	s.FileCount = &v
	return s
}

func (s *Partition) SetFileSizeInBytes(v int64) *Partition {
	s.FileSizeInBytes = &v
	return s
}

func (s *Partition) SetLastFileCreationTime(v int64) *Partition {
	s.LastFileCreationTime = &v
	return s
}

func (s *Partition) SetOptions(v map[string]*string) *Partition {
	s.Options = v
	return s
}

func (s *Partition) SetRecordCount(v int64) *Partition {
	s.RecordCount = &v
	return s
}

func (s *Partition) SetSpec(v map[string]interface{}) *Partition {
	s.Spec = v
	return s
}

func (s *Partition) SetStorageAction(v string) *Partition {
	s.StorageAction = &v
	return s
}

func (s *Partition) SetStorageActionParams(v map[string]*string) *Partition {
	s.StorageActionParams = v
	return s
}

func (s *Partition) SetStorageActionTimestamp(v int64) *Partition {
	s.StorageActionTimestamp = &v
	return s
}

func (s *Partition) SetStorageClass(v string) *Partition {
	s.StorageClass = &v
	return s
}

func (s *Partition) SetStorageRefreshStatus(v string) *Partition {
	s.StorageRefreshStatus = &v
	return s
}

func (s *Partition) SetTotalBuckets(v int32) *Partition {
	s.TotalBuckets = &v
	return s
}

func (s *Partition) SetUpdatedAt(v int64) *Partition {
	s.UpdatedAt = &v
	return s
}

func (s *Partition) SetUpdatedBy(v string) *Partition {
	s.UpdatedBy = &v
	return s
}

func (s *Partition) Validate() error {
	return dara.Validate(s)
}
