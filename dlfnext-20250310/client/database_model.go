// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDatabase interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *Database
	GetCreatedAt() *int64
	SetCreatedBy(v string) *Database
	GetCreatedBy() *string
	SetId(v string) *Database
	GetId() *string
	SetLocation(v string) *Database
	GetLocation() *string
	SetName(v string) *Database
	GetName() *string
	SetOptions(v map[string]*string) *Database
	GetOptions() map[string]*string
	SetOwner(v string) *Database
	GetOwner() *string
	SetStatus(v string) *Database
	GetStatus() *string
	SetTableCount(v int64) *Database
	GetTableCount() *int64
	SetUpdatedAt(v int64) *Database
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *Database
	GetUpdatedBy() *string
}

type Database struct {
	// The creation time.
	//
	// example:
	//
	// 1744970111419
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The creator.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// The database UUID.
	//
	// example:
	//
	// 1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The database storage path.
	//
	// example:
	//
	// oss://clg-paimon-xxx/db-xxx
	Location *string `json:"location,omitempty" xml:"location,omitempty"`
	// The database name.
	//
	// example:
	//
	// test_database
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The extended options.
	//
	// example:
	//
	// {"comment":"Created by test"}
	Options map[string]*string `json:"options,omitempty" xml:"options,omitempty"`
	// The database owner.
	//
	// example:
	//
	// acs:ram::[accountId]:root
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The database status.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The number of tables in the database.
	//
	// example:
	//
	// 0
	TableCount *int64 `json:"tableCount,omitempty" xml:"tableCount,omitempty"`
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

func (s Database) String() string {
	return dara.Prettify(s)
}

func (s Database) GoString() string {
	return s.String()
}

func (s *Database) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *Database) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *Database) GetId() *string {
	return s.Id
}

func (s *Database) GetLocation() *string {
	return s.Location
}

func (s *Database) GetName() *string {
	return s.Name
}

func (s *Database) GetOptions() map[string]*string {
	return s.Options
}

func (s *Database) GetOwner() *string {
	return s.Owner
}

func (s *Database) GetStatus() *string {
	return s.Status
}

func (s *Database) GetTableCount() *int64 {
	return s.TableCount
}

func (s *Database) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *Database) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *Database) SetCreatedAt(v int64) *Database {
	s.CreatedAt = &v
	return s
}

func (s *Database) SetCreatedBy(v string) *Database {
	s.CreatedBy = &v
	return s
}

func (s *Database) SetId(v string) *Database {
	s.Id = &v
	return s
}

func (s *Database) SetLocation(v string) *Database {
	s.Location = &v
	return s
}

func (s *Database) SetName(v string) *Database {
	s.Name = &v
	return s
}

func (s *Database) SetOptions(v map[string]*string) *Database {
	s.Options = v
	return s
}

func (s *Database) SetOwner(v string) *Database {
	s.Owner = &v
	return s
}

func (s *Database) SetStatus(v string) *Database {
	s.Status = &v
	return s
}

func (s *Database) SetTableCount(v int64) *Database {
	s.TableCount = &v
	return s
}

func (s *Database) SetUpdatedAt(v int64) *Database {
	s.UpdatedAt = &v
	return s
}

func (s *Database) SetUpdatedBy(v string) *Database {
	s.UpdatedBy = &v
	return s
}

func (s *Database) Validate() error {
	return dara.Validate(s)
}
