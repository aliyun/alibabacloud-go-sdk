// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTable interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *Table
	GetCreatedAt() *int64
	SetCreatedBy(v string) *Table
	GetCreatedBy() *string
	SetIcebergTableMetadata(v *IcebergTableMetadata) *Table
	GetIcebergTableMetadata() *IcebergTableMetadata
	SetId(v string) *Table
	GetId() *string
	SetIsExternal(v bool) *Table
	GetIsExternal() *bool
	SetName(v string) *Table
	GetName() *string
	SetOwner(v string) *Table
	GetOwner() *string
	SetPath(v string) *Table
	GetPath() *string
	SetSchema(v *Schema) *Table
	GetSchema() *Schema
	SetSchemaId(v int64) *Table
	GetSchemaId() *int64
	SetStatus(v string) *Table
	GetStatus() *string
	SetStorageAction(v string) *Table
	GetStorageAction() *string
	SetStorageActionParams(v map[string]*string) *Table
	GetStorageActionParams() map[string]*string
	SetStorageActionTimestamp(v int64) *Table
	GetStorageActionTimestamp() *int64
	SetStorageClass(v string) *Table
	GetStorageClass() *string
	SetStorageRefreshStatus(v string) *Table
	GetStorageRefreshStatus() *string
	SetType(v string) *Table
	GetType() *string
	SetUpdatedAt(v int64) *Table
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *Table
	GetUpdatedBy() *string
}

type Table struct {
	// The creation time.
	//
	// example:
	//
	// 1741266704867
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The creator.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// The Iceberg table metadata.
	IcebergTableMetadata *IcebergTableMetadata `json:"icebergTableMetadata,omitempty" xml:"icebergTableMetadata,omitempty"`
	// The UUID of the table.
	//
	// example:
	//
	// 1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Specifies whether the table is an external table.
	//
	// example:
	//
	// true
	IsExternal *bool `json:"isExternal,omitempty" xml:"isExternal,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// table_test
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The owner of the table.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The path of the table.
	//
	// example:
	//
	// oss://clg-paimon-xxx/db-xxx/tbl-xxxx
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The table schema information.
	Schema *Schema `json:"schema,omitempty" xml:"schema,omitempty"`
	// The ID of the table schema information.
	//
	// example:
	//
	// 1
	SchemaId *int64 `json:"schemaId,omitempty" xml:"schemaId,omitempty"`
	// The table status. A value of active indicates that the table is normal. A value of retained indicates that the table is soft-deleted but still retained in the recycle bin. A value of releasing indicates that the table is about to be permanently purged.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The storage class transition status.
	//
	// example:
	//
	// None
	StorageAction *string `json:"storageAction,omitempty" xml:"storageAction,omitempty"`
	// The parameters for the storage action.
	//
	// example:
	//
	// {"storage-lifecycle.restore-state.duration-day":"1"}
	StorageActionParams map[string]*string `json:"storageActionParams,omitempty" xml:"storageActionParams,omitempty"`
	// The time of the storage class transition.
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
	// The refresh status of the storage class.
	//
	// example:
	//
	// CONFIRMED
	StorageRefreshStatus *string `json:"storageRefreshStatus,omitempty" xml:"storageRefreshStatus,omitempty"`
	// The type.
	//
	// example:
	//
	// PAIMON
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1741266704867
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The updater.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
}

func (s Table) String() string {
	return dara.Prettify(s)
}

func (s Table) GoString() string {
	return s.String()
}

func (s *Table) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *Table) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *Table) GetIcebergTableMetadata() *IcebergTableMetadata {
	return s.IcebergTableMetadata
}

func (s *Table) GetId() *string {
	return s.Id
}

func (s *Table) GetIsExternal() *bool {
	return s.IsExternal
}

func (s *Table) GetName() *string {
	return s.Name
}

func (s *Table) GetOwner() *string {
	return s.Owner
}

func (s *Table) GetPath() *string {
	return s.Path
}

func (s *Table) GetSchema() *Schema {
	return s.Schema
}

func (s *Table) GetSchemaId() *int64 {
	return s.SchemaId
}

func (s *Table) GetStatus() *string {
	return s.Status
}

func (s *Table) GetStorageAction() *string {
	return s.StorageAction
}

func (s *Table) GetStorageActionParams() map[string]*string {
	return s.StorageActionParams
}

func (s *Table) GetStorageActionTimestamp() *int64 {
	return s.StorageActionTimestamp
}

func (s *Table) GetStorageClass() *string {
	return s.StorageClass
}

func (s *Table) GetStorageRefreshStatus() *string {
	return s.StorageRefreshStatus
}

func (s *Table) GetType() *string {
	return s.Type
}

func (s *Table) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *Table) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *Table) SetCreatedAt(v int64) *Table {
	s.CreatedAt = &v
	return s
}

func (s *Table) SetCreatedBy(v string) *Table {
	s.CreatedBy = &v
	return s
}

func (s *Table) SetIcebergTableMetadata(v *IcebergTableMetadata) *Table {
	s.IcebergTableMetadata = v
	return s
}

func (s *Table) SetId(v string) *Table {
	s.Id = &v
	return s
}

func (s *Table) SetIsExternal(v bool) *Table {
	s.IsExternal = &v
	return s
}

func (s *Table) SetName(v string) *Table {
	s.Name = &v
	return s
}

func (s *Table) SetOwner(v string) *Table {
	s.Owner = &v
	return s
}

func (s *Table) SetPath(v string) *Table {
	s.Path = &v
	return s
}

func (s *Table) SetSchema(v *Schema) *Table {
	s.Schema = v
	return s
}

func (s *Table) SetSchemaId(v int64) *Table {
	s.SchemaId = &v
	return s
}

func (s *Table) SetStatus(v string) *Table {
	s.Status = &v
	return s
}

func (s *Table) SetStorageAction(v string) *Table {
	s.StorageAction = &v
	return s
}

func (s *Table) SetStorageActionParams(v map[string]*string) *Table {
	s.StorageActionParams = v
	return s
}

func (s *Table) SetStorageActionTimestamp(v int64) *Table {
	s.StorageActionTimestamp = &v
	return s
}

func (s *Table) SetStorageClass(v string) *Table {
	s.StorageClass = &v
	return s
}

func (s *Table) SetStorageRefreshStatus(v string) *Table {
	s.StorageRefreshStatus = &v
	return s
}

func (s *Table) SetType(v string) *Table {
	s.Type = &v
	return s
}

func (s *Table) SetUpdatedAt(v int64) *Table {
	s.UpdatedAt = &v
	return s
}

func (s *Table) SetUpdatedBy(v string) *Table {
	s.UpdatedBy = &v
	return s
}

func (s *Table) Validate() error {
	if s.IcebergTableMetadata != nil {
		if err := s.IcebergTableMetadata.Validate(); err != nil {
			return err
		}
	}
	if s.Schema != nil {
		if err := s.Schema.Validate(); err != nil {
			return err
		}
	}
	return nil
}
