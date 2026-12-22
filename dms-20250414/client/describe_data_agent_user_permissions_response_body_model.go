// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDataAgentUserPermissionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeDataAgentUserPermissionsResponseBodyData) *DescribeDataAgentUserPermissionsResponseBody
	GetData() *DescribeDataAgentUserPermissionsResponseBodyData
	SetErrorCode(v string) *DescribeDataAgentUserPermissionsResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DescribeDataAgentUserPermissionsResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *DescribeDataAgentUserPermissionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeDataAgentUserPermissionsResponseBody
	GetSuccess() *bool
}

type DescribeDataAgentUserPermissionsResponseBody struct {
	// The computed data permissions of the user, including the default data access policy, table permissions, and row and column permissions.
	Data *DescribeDataAgentUserPermissionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The returned status code. A value of Success indicates success, and other values indicate errors.
	//
	// example:
	//
	// Success
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Specified parameter is not valid.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// E0D2-*****-A63B6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values: true and false.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeDataAgentUserPermissionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsResponseBody) GetData() *DescribeDataAgentUserPermissionsResponseBodyData {
	return s.Data
}

func (s *DescribeDataAgentUserPermissionsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeDataAgentUserPermissionsResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeDataAgentUserPermissionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDataAgentUserPermissionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeDataAgentUserPermissionsResponseBody) SetData(v *DescribeDataAgentUserPermissionsResponseBodyData) *DescribeDataAgentUserPermissionsResponseBody {
	s.Data = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBody) SetErrorCode(v string) *DescribeDataAgentUserPermissionsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBody) SetErrorMessage(v string) *DescribeDataAgentUserPermissionsResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBody) SetRequestId(v string) *DescribeDataAgentUserPermissionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBody) SetSuccess(v bool) *DescribeDataAgentUserPermissionsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDataAgentUserPermissionsResponseBodyData struct {
	// The default data access policy. Valid values: DENY and ALLOW. This policy is used only when the database has no explicit table permission records.
	//
	// example:
	//
	// DENY
	DataPermissionDefaultPolicy *string `json:"DataPermissionDefaultPolicy,omitempty" xml:"DataPermissionDefaultPolicy,omitempty"`
	// The list of row and column permissions organized by database and table. If a column matches both allow and deny rules, the deny rule takes precedence.
	RowColumnPermissions []*DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions `json:"RowColumnPermissions,omitempty" xml:"RowColumnPermissions,omitempty" type:"Repeated"`
	// The list of table permissions organized by database. If a table matches both allow and deny rules, the deny rule takes precedence.
	TablePermissions []*DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions `json:"TablePermissions,omitempty" xml:"TablePermissions,omitempty" type:"Repeated"`
}

func (s DescribeDataAgentUserPermissionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) GetDataPermissionDefaultPolicy() *string {
	return s.DataPermissionDefaultPolicy
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) GetRowColumnPermissions() []*DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions {
	return s.RowColumnPermissions
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) GetTablePermissions() []*DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions {
	return s.TablePermissions
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) SetDataPermissionDefaultPolicy(v string) *DescribeDataAgentUserPermissionsResponseBodyData {
	s.DataPermissionDefaultPolicy = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) SetRowColumnPermissions(v []*DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) *DescribeDataAgentUserPermissionsResponseBodyData {
	s.RowColumnPermissions = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) SetTablePermissions(v []*DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) *DescribeDataAgentUserPermissionsResponseBodyData {
	s.TablePermissions = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyData) Validate() error {
	if s.RowColumnPermissions != nil {
		for _, item := range s.RowColumnPermissions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TablePermissions != nil {
		for _, item := range s.TablePermissions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions struct {
	// The list of column names that are allowed to be accessed in this row and column permission record. Wildcard `*` is supported. An empty value indicates that this list is not configured.
	AllowedColumns []*string `json:"AllowedColumns,omitempty" xml:"AllowedColumns,omitempty" type:"Repeated"`
	// The database identifier for this row and column permission. Wildcard `*` is supported.
	//
	// example:
	//
	// test
	DatabaseKey *string `json:"DatabaseKey,omitempty" xml:"DatabaseKey,omitempty"`
	// The list of column names that are denied access in this row and column permission record. Wildcard `*` is supported. An empty value indicates that this list is not configured.
	DeniedColumns []*string `json:"DeniedColumns,omitempty" xml:"DeniedColumns,omitempty" type:"Repeated"`
	// The row filter condition for this row and column permission. For example, `month=\"b\"` indicates filtering by the month field. An empty value indicates that no row filtering is performed.
	//
	// example:
	//
	// month=\"b\"
	RowFilter *string `json:"RowFilter,omitempty" xml:"RowFilter,omitempty"`
	// The table name for this row and column permission. Wildcard `*` is supported.
	//
	// example:
	//
	// sales
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) GetAllowedColumns() []*string {
	return s.AllowedColumns
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) GetDatabaseKey() *string {
	return s.DatabaseKey
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) GetDeniedColumns() []*string {
	return s.DeniedColumns
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) GetRowFilter() *string {
	return s.RowFilter
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) GetTableName() *string {
	return s.TableName
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) SetAllowedColumns(v []*string) *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions {
	s.AllowedColumns = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) SetDatabaseKey(v string) *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions {
	s.DatabaseKey = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) SetDeniedColumns(v []*string) *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions {
	s.DeniedColumns = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) SetRowFilter(v string) *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions {
	s.RowFilter = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) SetTableName(v string) *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions {
	s.TableName = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataRowColumnPermissions) Validate() error {
	return dara.Validate(s)
}

type DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions struct {
	// The list of table names that are allowed to be accessed in this database permission record. Wildcard `*` is supported. An empty value indicates that this list is not configured.
	AllowedTables []*string `json:"AllowedTables,omitempty" xml:"AllowedTables,omitempty" type:"Repeated"`
	// The database identifier for this table permission. Wildcard `*` is supported.
	//
	// example:
	//
	// test
	DatabaseKey *string `json:"DatabaseKey,omitempty" xml:"DatabaseKey,omitempty"`
	// The list of table names that are denied access in this database permission record. Wildcard `*` is supported. An empty value indicates that this list is not configured.
	DeniedTables []*string `json:"DeniedTables,omitempty" xml:"DeniedTables,omitempty" type:"Repeated"`
}

func (s DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) GoString() string {
	return s.String()
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) GetAllowedTables() []*string {
	return s.AllowedTables
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) GetDatabaseKey() *string {
	return s.DatabaseKey
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) GetDeniedTables() []*string {
	return s.DeniedTables
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) SetAllowedTables(v []*string) *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions {
	s.AllowedTables = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) SetDatabaseKey(v string) *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions {
	s.DatabaseKey = &v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) SetDeniedTables(v []*string) *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions {
	s.DeniedTables = v
	return s
}

func (s *DescribeDataAgentUserPermissionsResponseBodyDataTablePermissions) Validate() error {
	return dara.Validate(s)
}
