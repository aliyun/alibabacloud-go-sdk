// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRowPermissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *UpdateRowPermissionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateRowPermissionRequest
	GetOpUserId() *string
	SetUpdateRowPermissionCommand(v *UpdateRowPermissionRequestUpdateRowPermissionCommand) *UpdateRowPermissionRequest
	GetUpdateRowPermissionCommand() *UpdateRowPermissionRequestUpdateRowPermissionCommand
}

type UpdateRowPermissionRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The request command.
	//
	// This parameter is required.
	UpdateRowPermissionCommand *UpdateRowPermissionRequestUpdateRowPermissionCommand `json:"UpdateRowPermissionCommand,omitempty" xml:"UpdateRowPermissionCommand,omitempty" type:"Struct"`
}

func (s UpdateRowPermissionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequest) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateRowPermissionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateRowPermissionRequest) GetUpdateRowPermissionCommand() *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	return s.UpdateRowPermissionCommand
}

func (s *UpdateRowPermissionRequest) SetOpTenantId(v int64) *UpdateRowPermissionRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateRowPermissionRequest) SetOpUserId(v string) *UpdateRowPermissionRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateRowPermissionRequest) SetUpdateRowPermissionCommand(v *UpdateRowPermissionRequestUpdateRowPermissionCommand) *UpdateRowPermissionRequest {
	s.UpdateRowPermissionCommand = v
	return s
}

func (s *UpdateRowPermissionRequest) Validate() error {
	if s.UpdateRowPermissionCommand != nil {
		if err := s.UpdateRowPermissionCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateRowPermissionRequestUpdateRowPermissionCommand struct {
	// The mapped columns.
	//
	// This parameter is required.
	MappingColumns []*UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns `json:"MappingColumns,omitempty" xml:"MappingColumns,omitempty" type:"Repeated"`
	// The row-level permission description.
	//
	// example:
	//
	// Control business data
	RowPermissionDesc *string `json:"RowPermissionDesc,omitempty" xml:"RowPermissionDesc,omitempty"`
	// The row-level permission ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30009999
	RowPermissionId *int64 `json:"RowPermissionId,omitempty" xml:"RowPermissionId,omitempty"`
	// The row-level permission name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Business control
	RowPermissionName *string `json:"RowPermissionName,omitempty" xml:"RowPermissionName,omitempty"`
	// The rules.
	Rules []*UpdateRowPermissionRequestUpdateRowPermissionCommandRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
	// The related tables.
	Tables []*UpdateRowPermissionRequestUpdateRowPermissionCommandTables `json:"Tables,omitempty" xml:"Tables,omitempty" type:"Repeated"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommand) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) GetMappingColumns() []*UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns {
	return s.MappingColumns
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) GetRowPermissionDesc() *string {
	return s.RowPermissionDesc
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) GetRowPermissionId() *int64 {
	return s.RowPermissionId
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) GetRowPermissionName() *string {
	return s.RowPermissionName
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) GetRules() []*UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	return s.Rules
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) GetTables() []*UpdateRowPermissionRequestUpdateRowPermissionCommandTables {
	return s.Tables
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) SetMappingColumns(v []*UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	s.MappingColumns = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) SetRowPermissionDesc(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	s.RowPermissionDesc = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) SetRowPermissionId(v int64) *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	s.RowPermissionId = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) SetRowPermissionName(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	s.RowPermissionName = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) SetRules(v []*UpdateRowPermissionRequestUpdateRowPermissionCommandRules) *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	s.Rules = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) SetTables(v []*UpdateRowPermissionRequestUpdateRowPermissionCommandTables) *UpdateRowPermissionRequestUpdateRowPermissionCommand {
	s.Tables = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommand) Validate() error {
	if s.MappingColumns != nil {
		for _, item := range s.MappingColumns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tables != nil {
		for _, item := range s.Tables {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns struct {
	// The description of the mapped column.
	//
	// example:
	//
	// Business ID
	ColumnDesc *string `json:"ColumnDesc,omitempty" xml:"ColumnDesc,omitempty"`
	// The name of the mapped column.
	//
	// This parameter is required.
	//
	// example:
	//
	// business_id
	ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
	// The type of the mapped column.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	ColumnType *string `json:"ColumnType,omitempty" xml:"ColumnType,omitempty"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) GetColumnDesc() *string {
	return s.ColumnDesc
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) GetColumnName() *string {
	return s.ColumnName
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) GetColumnType() *string {
	return s.ColumnType
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) SetColumnDesc(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns {
	s.ColumnDesc = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) SetColumnName(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns {
	s.ColumnName = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) SetColumnType(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns {
	s.ColumnType = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandMappingColumns) Validate() error {
	return dara.Validate(s)
}

type UpdateRowPermissionRequestUpdateRowPermissionCommandRules struct {
	// The rule expressions.
	//
	// This parameter is required.
	Expressions []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions `json:"Expressions,omitempty" xml:"Expressions,omitempty" type:"Repeated"`
	// Specifies whether to delete the rule.
	//
	// example:
	//
	// true
	IsDelete *bool `json:"IsDelete,omitempty" xml:"IsDelete,omitempty"`
	// The name of the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// Control business IDs greater than 100
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The scope type of the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// SELECT_COLUMN
	ScopeType *string `json:"ScopeType,omitempty" xml:"ScopeType,omitempty"`
	// The status of the rule.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The accounts bound to the rule.
	UserMappingList []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList `json:"UserMappingList,omitempty" xml:"UserMappingList,omitempty" type:"Repeated"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GetExpressions() []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions {
	return s.Expressions
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GetIsDelete() *bool {
	return s.IsDelete
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GetRuleName() *string {
	return s.RuleName
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GetScopeType() *string {
	return s.ScopeType
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GetStatus() *int32 {
	return s.Status
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) GetUserMappingList() []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList {
	return s.UserMappingList
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) SetExpressions(v []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) *UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	s.Expressions = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) SetIsDelete(v bool) *UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	s.IsDelete = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) SetRuleName(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	s.RuleName = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) SetScopeType(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	s.ScopeType = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) SetStatus(v int32) *UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	s.Status = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) SetUserMappingList(v []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) *UpdateRowPermissionRequestUpdateRowPermissionCommandRules {
	s.UserMappingList = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRules) Validate() error {
	if s.Expressions != nil {
		for _, item := range s.Expressions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UserMappingList != nil {
		for _, item := range s.UserMappingList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions struct {
	// The name of the mapped column.
	//
	// This parameter is required.
	//
	// example:
	//
	// business_id
	MappingColumnName *string `json:"MappingColumnName,omitempty" xml:"MappingColumnName,omitempty"`
	// The operator of the expression.
	//
	// This parameter is required.
	//
	// example:
	//
	// OR
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The sub-expressions.
	//
	// This parameter is required.
	SubConditions []interface{} `json:"SubConditions,omitempty" xml:"SubConditions,omitempty" type:"Repeated"`
	// The type of the expression.
	//
	// This parameter is required.
	//
	// example:
	//
	// EXPRESSION
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The values of the expression operands.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) GetMappingColumnName() *string {
	return s.MappingColumnName
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) GetOperator() *string {
	return s.Operator
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) GetSubConditions() []interface{} {
	return s.SubConditions
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) GetType() *string {
	return s.Type
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) GetValues() []*string {
	return s.Values
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) SetMappingColumnName(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions {
	s.MappingColumnName = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) SetOperator(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions {
	s.Operator = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) SetSubConditions(v []interface{}) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions {
	s.SubConditions = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) SetType(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions {
	s.Type = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) SetValues(v []*string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions {
	s.Values = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesExpressions) Validate() error {
	return dara.Validate(s)
}

type UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList struct {
	// The type of the account bound to the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// PERSONAL
	AccountType *string `json:"AccountType,omitempty" xml:"AccountType,omitempty"`
	// The accounts bound to the rule.
	//
	// This parameter is required.
	Accounts []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts `json:"Accounts,omitempty" xml:"Accounts,omitempty" type:"Repeated"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) GetAccountType() *string {
	return s.AccountType
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) GetAccounts() []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts {
	return s.Accounts
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) SetAccountType(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList {
	s.AccountType = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) SetAccounts(v []*UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList {
	s.Accounts = v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingList) Validate() error {
	if s.Accounts != nil {
		for _, item := range s.Accounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts struct {
	// The ID of the account bound to the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	AccountId *string `json:"AccountId,omitempty" xml:"AccountId,omitempty"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts) GetAccountId() *string {
	return s.AccountId
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts) SetAccountId(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts {
	s.AccountId = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandRulesUserMappingListAccounts) Validate() error {
	return dara.Validate(s)
}

type UpdateRowPermissionRequestUpdateRowPermissionCommandTables struct {
	// The column of the table.
	//
	// This parameter is required.
	//
	// example:
	//
	// business_id
	ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
	// The name of the mapped column.
	//
	// This parameter is required.
	//
	// example:
	//
	// business_id
	MappingColumnName *string `json:"MappingColumnName,omitempty" xml:"MappingColumnName,omitempty"`
	// The GUID of the table.
	//
	// This parameter is required.
	//
	// example:
	//
	// odps.300199897.project_name.table_name
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandTables) String() string {
	return dara.Prettify(s)
}

func (s UpdateRowPermissionRequestUpdateRowPermissionCommandTables) GoString() string {
	return s.String()
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) GetColumnName() *string {
	return s.ColumnName
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) GetMappingColumnName() *string {
	return s.MappingColumnName
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) GetResourceId() *string {
	return s.ResourceId
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) SetColumnName(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandTables {
	s.ColumnName = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) SetMappingColumnName(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandTables {
	s.MappingColumnName = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) SetResourceId(v string) *UpdateRowPermissionRequestUpdateRowPermissionCommandTables {
	s.ResourceId = &v
	return s
}

func (s *UpdateRowPermissionRequestUpdateRowPermissionCommandTables) Validate() error {
	return dara.Validate(s)
}
