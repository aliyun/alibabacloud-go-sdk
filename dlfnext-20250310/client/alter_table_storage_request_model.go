// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlterTableStorageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetStorageAction(v string) *AlterTableStorageRequest
	GetStorageAction() *string
	SetStorageActionParams(v map[string]*string) *AlterTableStorageRequest
	GetStorageActionParams() map[string]*string
	SetStorageClass(v string) *AlterTableStorageRequest
	GetStorageClass() *string
}

type AlterTableStorageRequest struct {
	// The storage action to be performed. This parameter is required. Valid values: TO_RESTORE (restores an Archive or Cold Archive table), TO_STANDARD (converts the storage class to Standard), TO_IA (converts the storage class to Infrequent Access), TO_ARCHIVE (converts the storage class to Archive), and TO_COLD_ARCHIVE (converts the storage class to Cold Archive).
	//
	// example:
	//
	// TO_RESTORE
	StorageAction *string `json:"storageAction,omitempty" xml:"storageAction,omitempty"`
	// The extended parameters for the storage action, specified as key-value pairs. This parameter is optional and applies only when storageAction is set to TO_RESTORE. You can specify the key storage-lifecycle.restore-state.duration-day to set the number of days for which the restored state is retained. Valid values: 1 to 7 for Archive storage and 1 to 365 for Cold Archive storage. Default value: 1. Do not specify this parameter when you perform other storage class conversion actions.
	StorageActionParams map[string]*string `json:"storageActionParams,omitempty" xml:"storageActionParams,omitempty"`
	// A reserved field. Do not specify an actual storage class enum value when you call this operation. Leave this parameter empty or set it to NONE. Specify the target operation by using storageAction.
	//
	// example:
	//
	// NONE
	StorageClass *string `json:"storageClass,omitempty" xml:"storageClass,omitempty"`
}

func (s AlterTableStorageRequest) String() string {
	return dara.Prettify(s)
}

func (s AlterTableStorageRequest) GoString() string {
	return s.String()
}

func (s *AlterTableStorageRequest) GetStorageAction() *string {
	return s.StorageAction
}

func (s *AlterTableStorageRequest) GetStorageActionParams() map[string]*string {
	return s.StorageActionParams
}

func (s *AlterTableStorageRequest) GetStorageClass() *string {
	return s.StorageClass
}

func (s *AlterTableStorageRequest) SetStorageAction(v string) *AlterTableStorageRequest {
	s.StorageAction = &v
	return s
}

func (s *AlterTableStorageRequest) SetStorageActionParams(v map[string]*string) *AlterTableStorageRequest {
	s.StorageActionParams = v
	return s
}

func (s *AlterTableStorageRequest) SetStorageClass(v string) *AlterTableStorageRequest {
	s.StorageClass = &v
	return s
}

func (s *AlterTableStorageRequest) Validate() error {
	return dara.Validate(s)
}
