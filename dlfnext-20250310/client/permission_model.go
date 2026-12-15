// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPermission interface {
	dara.Model
	String() string
	GoString() string
	SetAccess(v string) *Permission
	GetAccess() *string
	SetColumnMasking(v map[string]*ColumnMask) *Permission
	GetColumnMasking() map[string]*ColumnMask
	SetColumns(v *PermissionColumns) *Permission
	GetColumns() *PermissionColumns
	SetDatabase(v string) *Permission
	GetDatabase() *string
	SetExpireTime(v string) *Permission
	GetExpireTime() *string
	SetFunction(v string) *Permission
	GetFunction() *string
	SetPrincipal(v string) *Permission
	GetPrincipal() *string
	SetResourceType(v string) *Permission
	GetResourceType() *string
	SetRowFilter(v *RowFilter) *Permission
	GetRowFilter() *RowFilter
	SetTable(v string) *Permission
	GetTable() *string
	SetView(v string) *Permission
	GetView() *string
}

type Permission struct {
	// The access type.
	//
	// example:
	//
	// DROP
	Access *string `json:"access,omitempty" xml:"access,omitempty"`
	// The column masking transformation rules mapped by column name. The key is the column name, and the value is the corresponding masking transformation configuration.
	//
	// example:
	//
	// {
	//
	//   "phone": {
	//
	//     "expression": "CONCAT(\"***-**-****\")"
	//
	//   }
	//
	// }
	ColumnMasking map[string]*ColumnMask `json:"columnMasking,omitempty" xml:"columnMasking,omitempty"`
	// The custom columns.
	Columns *PermissionColumns `json:"columns,omitempty" xml:"columns,omitempty" type:"Struct"`
	// The database name.
	//
	// example:
	//
	// database_name
	Database *string `json:"database,omitempty" xml:"database,omitempty"`
	// The expiration time.
	//
	// example:
	//
	// 1762398431157
	ExpireTime *string `json:"expireTime,omitempty" xml:"expireTime,omitempty"`
	// The function name.
	//
	// example:
	//
	// function_name
	Function *string `json:"function,omitempty" xml:"function,omitempty"`
	// The user resource descriptor.
	//
	// example:
	//
	// acs:ram::[accountId]:user/user_name
	Principal *string `json:"principal,omitempty" xml:"principal,omitempty"`
	// The permission resource type.
	//
	// example:
	//
	// CATALOG
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The row filter.
	RowFilter *RowFilter `json:"rowFilter,omitempty" xml:"rowFilter,omitempty"`
	// The table name.
	//
	// example:
	//
	// table_name
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The view name.
	//
	// example:
	//
	// view_name
	View *string `json:"view,omitempty" xml:"view,omitempty"`
}

func (s Permission) String() string {
	return dara.Prettify(s)
}

func (s Permission) GoString() string {
	return s.String()
}

func (s *Permission) GetAccess() *string {
	return s.Access
}

func (s *Permission) GetColumnMasking() map[string]*ColumnMask {
	return s.ColumnMasking
}

func (s *Permission) GetColumns() *PermissionColumns {
	return s.Columns
}

func (s *Permission) GetDatabase() *string {
	return s.Database
}

func (s *Permission) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *Permission) GetFunction() *string {
	return s.Function
}

func (s *Permission) GetPrincipal() *string {
	return s.Principal
}

func (s *Permission) GetResourceType() *string {
	return s.ResourceType
}

func (s *Permission) GetRowFilter() *RowFilter {
	return s.RowFilter
}

func (s *Permission) GetTable() *string {
	return s.Table
}

func (s *Permission) GetView() *string {
	return s.View
}

func (s *Permission) SetAccess(v string) *Permission {
	s.Access = &v
	return s
}

func (s *Permission) SetColumnMasking(v map[string]*ColumnMask) *Permission {
	s.ColumnMasking = v
	return s
}

func (s *Permission) SetColumns(v *PermissionColumns) *Permission {
	s.Columns = v
	return s
}

func (s *Permission) SetDatabase(v string) *Permission {
	s.Database = &v
	return s
}

func (s *Permission) SetExpireTime(v string) *Permission {
	s.ExpireTime = &v
	return s
}

func (s *Permission) SetFunction(v string) *Permission {
	s.Function = &v
	return s
}

func (s *Permission) SetPrincipal(v string) *Permission {
	s.Principal = &v
	return s
}

func (s *Permission) SetResourceType(v string) *Permission {
	s.ResourceType = &v
	return s
}

func (s *Permission) SetRowFilter(v *RowFilter) *Permission {
	s.RowFilter = v
	return s
}

func (s *Permission) SetTable(v string) *Permission {
	s.Table = &v
	return s
}

func (s *Permission) SetView(v string) *Permission {
	s.View = &v
	return s
}

func (s *Permission) Validate() error {
	if s.Columns != nil {
		if err := s.Columns.Validate(); err != nil {
			return err
		}
	}
	if s.RowFilter != nil {
		if err := s.RowFilter.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PermissionColumns struct {
	// The list of included column names.
	ColumnNames []*string `json:"columnNames,omitempty" xml:"columnNames,omitempty" type:"Repeated"`
	// The list of excluded column names.
	ExcludedColumnNames []*string `json:"excludedColumnNames,omitempty" xml:"excludedColumnNames,omitempty" type:"Repeated"`
}

func (s PermissionColumns) String() string {
	return dara.Prettify(s)
}

func (s PermissionColumns) GoString() string {
	return s.String()
}

func (s *PermissionColumns) GetColumnNames() []*string {
	return s.ColumnNames
}

func (s *PermissionColumns) GetExcludedColumnNames() []*string {
	return s.ExcludedColumnNames
}

func (s *PermissionColumns) SetColumnNames(v []*string) *PermissionColumns {
	s.ColumnNames = v
	return s
}

func (s *PermissionColumns) SetExcludedColumnNames(v []*string) *PermissionColumns {
	s.ExcludedColumnNames = v
	return s
}

func (s *PermissionColumns) Validate() error {
	return dara.Validate(s)
}
