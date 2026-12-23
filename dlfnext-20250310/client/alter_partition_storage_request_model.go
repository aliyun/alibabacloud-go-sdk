// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlterPartitionStorageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPartitionName(v string) *AlterPartitionStorageRequest
	GetPartitionName() *string
	SetStorageAction(v string) *AlterPartitionStorageRequest
	GetStorageAction() *string
	SetStorageActionParams(v map[string]*string) *AlterPartitionStorageRequest
	GetStorageActionParams() map[string]*string
	SetStorageClass(v string) *AlterPartitionStorageRequest
	GetStorageClass() *string
}

type AlterPartitionStorageRequest struct {
	// The name of the target partition. This parameter is required. Concatenate the partition keys in the order of the table partition keys in the key=value format, and separate multi-level partitions with a forward slash (/).
	//
	// example:
	//
	// dt=2026-12-01/hr=10
	PartitionName *string `json:"partitionName,omitempty" xml:"partitionName,omitempty"`
	// The storage action to be executed. This parameter is required. Valid values:
	//
	// - TO_RESTORE: Restores an archive or cold archive partition.
	//
	// - TO_STANDARD: Transitions the partition to standard storage.
	//
	// - TO_IA: Transitions the partition to Infrequent Access storage.
	//
	// - TO_ARCHIVE: Transitions the partition to archive storage.
	//
	// - TO_COLD_ARCHIVE: Transitions the partition to cold archive storage.
	//
	// example:
	//
	// TO_RESTORE
	StorageAction *string `json:"storageAction,omitempty" xml:"storageAction,omitempty"`
	// The extended parameters for the storage action in key-value pairs. Only when storageAction is set to TO_RESTORE, you can optionally pass the key storage-lifecycle.restore-state.duration-day to specify the restore duration in days. Archive storage supports 1 to 7 days, and cold archive storage supports 1 to 365 days. The default value is 1 if this parameter is not specified. Do not pass this parameter when executing other storage class transition actions.
	StorageActionParams map[string]*string `json:"storageActionParams,omitempty" xml:"storageActionParams,omitempty"`
	// A reserved field. Do not pass an actual storage class enumeration when calling this operation. Leave it empty or pass NONE. Specify the target operation uniformly through storageAction.
	//
	// example:
	//
	// NONE
	StorageClass *string `json:"storageClass,omitempty" xml:"storageClass,omitempty"`
}

func (s AlterPartitionStorageRequest) String() string {
	return dara.Prettify(s)
}

func (s AlterPartitionStorageRequest) GoString() string {
	return s.String()
}

func (s *AlterPartitionStorageRequest) GetPartitionName() *string {
	return s.PartitionName
}

func (s *AlterPartitionStorageRequest) GetStorageAction() *string {
	return s.StorageAction
}

func (s *AlterPartitionStorageRequest) GetStorageActionParams() map[string]*string {
	return s.StorageActionParams
}

func (s *AlterPartitionStorageRequest) GetStorageClass() *string {
	return s.StorageClass
}

func (s *AlterPartitionStorageRequest) SetPartitionName(v string) *AlterPartitionStorageRequest {
	s.PartitionName = &v
	return s
}

func (s *AlterPartitionStorageRequest) SetStorageAction(v string) *AlterPartitionStorageRequest {
	s.StorageAction = &v
	return s
}

func (s *AlterPartitionStorageRequest) SetStorageActionParams(v map[string]*string) *AlterPartitionStorageRequest {
	s.StorageActionParams = v
	return s
}

func (s *AlterPartitionStorageRequest) SetStorageClass(v string) *AlterPartitionStorageRequest {
	s.StorageClass = &v
	return s
}

func (s *AlterPartitionStorageRequest) Validate() error {
	return dara.Validate(s)
}
