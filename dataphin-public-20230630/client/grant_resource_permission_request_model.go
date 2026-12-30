// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGrantResourcePermissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGrantCommand(v *GrantResourcePermissionRequestGrantCommand) *GrantResourcePermissionRequest
	GetGrantCommand() *GrantResourcePermissionRequestGrantCommand
	SetOpTenantId(v int64) *GrantResourcePermissionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GrantResourcePermissionRequest
	GetOpUserId() *string
}

type GrantResourcePermissionRequest struct {
	// The grant request.
	//
	// This parameter is required.
	GrantCommand *GrantResourcePermissionRequestGrantCommand `json:"GrantCommand,omitempty" xml:"GrantCommand,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
}

func (s GrantResourcePermissionRequest) String() string {
	return dara.Prettify(s)
}

func (s GrantResourcePermissionRequest) GoString() string {
	return s.String()
}

func (s *GrantResourcePermissionRequest) GetGrantCommand() *GrantResourcePermissionRequestGrantCommand {
	return s.GrantCommand
}

func (s *GrantResourcePermissionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GrantResourcePermissionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GrantResourcePermissionRequest) SetGrantCommand(v *GrantResourcePermissionRequestGrantCommand) *GrantResourcePermissionRequest {
	s.GrantCommand = v
	return s
}

func (s *GrantResourcePermissionRequest) SetOpTenantId(v int64) *GrantResourcePermissionRequest {
	s.OpTenantId = &v
	return s
}

func (s *GrantResourcePermissionRequest) SetOpUserId(v string) *GrantResourcePermissionRequest {
	s.OpUserId = &v
	return s
}

func (s *GrantResourcePermissionRequest) Validate() error {
	if s.GrantCommand != nil {
		if err := s.GrantCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GrantResourcePermissionRequestGrantCommand struct {
	// Specifies the account type for the entire UserIdList. Valid values: PERSONAL for individual accounts, USER_GROUP for user groups, and PRODUCE for production accounts. If omitted, the server identifies individual and production accounts one by one. When granting permissions to a user group, you must explicitly pass USER_GROUP. For full-scope authorization, you can omit this field or pass PRODUCE, and the server will still verify the actual account type for each ID. Example: `"PRODUCE"` corresponds to a production account, `"USER_GROUP"` corresponds to a user group, and `"PERSONAL"` corresponds to an individual account.
	//
	// example:
	//
	// PRODUCE
	AccountType *string `json:"AccountType,omitempty" xml:"AccountType,omitempty"`
	// If omitted, permissions are granted based on the specific resources listed in ResourceList. For single-engine tenants, you can pass projectAllTable to grant permissions on all tables in the selected environment of the project, or pass bizUnitAllLogicTable to grant permissions on all logical tables in the selected environment of the data block. Both full-scope authorizations require that every ID in UserIdList corresponds to a real production account. If any account does not meet this requirement, the entire batch is rejected. Example: `"projectAllTable"` grants full-scope permissions for the project, `"bizUnitAllLogicTable"` grants full-scope permissions for the block, and this field can be omitted when authorizing only a single table.
	//
	// example:
	//
	// projectAllTable
	AuthScope *string `json:"AuthScope,omitempty" xml:"AuthScope,omitempty"`
	// The expiration timestamp in milliseconds.
	//
	// example:
	//
	// 1717343597000
	EffectiveEnd *string `json:"EffectiveEnd,omitempty" xml:"EffectiveEnd,omitempty"`
	// The operation type.
	//
	// This parameter is required.
	OperateList []*string `json:"OperateList,omitempty" xml:"OperateList,omitempty" type:"Repeated"`
	// The reason for authorization.
	//
	// example:
	//
	// Required for business data analytics
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The request-level default environment for full-scope authorization of a project or block. Valid values: DEV for the development environment and PROD for the production environment. Each resource item prioritizes its own ResourceEnv. If omitted at the item level, this field is used. If omitted in both places, PROD is used. Example: `"DEV"` authorizes resources without item-specific environments to the development environment, and `"PROD"` authorizes them to the production environment.
	//
	// example:
	//
	// PROD
	ResourceEnv *string `json:"ResourceEnv,omitempty" xml:"ResourceEnv,omitempty"`
	// The resources.
	//
	// This parameter is required.
	ResourceList []*GrantResourcePermissionRequestGrantCommandResourceList `json:"ResourceList,omitempty" xml:"ResourceList,omitempty" type:"Repeated"`
	// The resource type.
	//
	// This parameter is required.
	//
	// example:
	//
	// PHYSICAL_TABLE
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The users pending authorization.
	//
	// This parameter is required.
	UserIdList []*string `json:"UserIdList,omitempty" xml:"UserIdList,omitempty" type:"Repeated"`
}

func (s GrantResourcePermissionRequestGrantCommand) String() string {
	return dara.Prettify(s)
}

func (s GrantResourcePermissionRequestGrantCommand) GoString() string {
	return s.String()
}

func (s *GrantResourcePermissionRequestGrantCommand) GetAccountType() *string {
	return s.AccountType
}

func (s *GrantResourcePermissionRequestGrantCommand) GetAuthScope() *string {
	return s.AuthScope
}

func (s *GrantResourcePermissionRequestGrantCommand) GetEffectiveEnd() *string {
	return s.EffectiveEnd
}

func (s *GrantResourcePermissionRequestGrantCommand) GetOperateList() []*string {
	return s.OperateList
}

func (s *GrantResourcePermissionRequestGrantCommand) GetReason() *string {
	return s.Reason
}

func (s *GrantResourcePermissionRequestGrantCommand) GetResourceEnv() *string {
	return s.ResourceEnv
}

func (s *GrantResourcePermissionRequestGrantCommand) GetResourceList() []*GrantResourcePermissionRequestGrantCommandResourceList {
	return s.ResourceList
}

func (s *GrantResourcePermissionRequestGrantCommand) GetResourceType() *string {
	return s.ResourceType
}

func (s *GrantResourcePermissionRequestGrantCommand) GetUserIdList() []*string {
	return s.UserIdList
}

func (s *GrantResourcePermissionRequestGrantCommand) SetAccountType(v string) *GrantResourcePermissionRequestGrantCommand {
	s.AccountType = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetAuthScope(v string) *GrantResourcePermissionRequestGrantCommand {
	s.AuthScope = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetEffectiveEnd(v string) *GrantResourcePermissionRequestGrantCommand {
	s.EffectiveEnd = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetOperateList(v []*string) *GrantResourcePermissionRequestGrantCommand {
	s.OperateList = v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetReason(v string) *GrantResourcePermissionRequestGrantCommand {
	s.Reason = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetResourceEnv(v string) *GrantResourcePermissionRequestGrantCommand {
	s.ResourceEnv = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetResourceList(v []*GrantResourcePermissionRequestGrantCommandResourceList) *GrantResourcePermissionRequestGrantCommand {
	s.ResourceList = v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetResourceType(v string) *GrantResourcePermissionRequestGrantCommand {
	s.ResourceType = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) SetUserIdList(v []*string) *GrantResourcePermissionRequestGrantCommand {
	s.UserIdList = v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommand) Validate() error {
	if s.ResourceList != nil {
		for _, item := range s.ResourceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GrantResourcePermissionRequestGrantCommandResourceList struct {
	// The authorization environment for the current project or data block. Valid values: DEV and PROD. This field takes precedence over GrantCommand.ResourceEnv. For example, if DEV is specified at the request level and PROD is specified for a specific resource item, the item is authorized in the PROD environment. To grant both DEV and PROD permissions for the same project or block, include two identical ResourceIds in ResourceList and specify DEV and PROD for each. Example: `{"ResourceId":"20001","ResourceEnv":"PROD"}` authorizes the item in the PROD environment.
	//
	// example:
	//
	// DEV
	ResourceEnv *string `json:"ResourceEnv,omitempty" xml:"ResourceEnv,omitempty"`
	// The resource ID.
	//
	// example:
	//
	// hadoop.300000806.data_distill.behavior_gameinfor_01
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s GrantResourcePermissionRequestGrantCommandResourceList) String() string {
	return dara.Prettify(s)
}

func (s GrantResourcePermissionRequestGrantCommandResourceList) GoString() string {
	return s.String()
}

func (s *GrantResourcePermissionRequestGrantCommandResourceList) GetResourceEnv() *string {
	return s.ResourceEnv
}

func (s *GrantResourcePermissionRequestGrantCommandResourceList) GetResourceId() *string {
	return s.ResourceId
}

func (s *GrantResourcePermissionRequestGrantCommandResourceList) SetResourceEnv(v string) *GrantResourcePermissionRequestGrantCommandResourceList {
	s.ResourceEnv = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommandResourceList) SetResourceId(v string) *GrantResourcePermissionRequestGrantCommandResourceList {
	s.ResourceId = &v
	return s
}

func (s *GrantResourcePermissionRequestGrantCommandResourceList) Validate() error {
	return dara.Validate(s)
}
