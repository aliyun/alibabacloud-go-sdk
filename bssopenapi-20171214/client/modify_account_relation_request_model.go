// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAccountRelationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChildNick(v string) *ModifyAccountRelationRequest
	GetChildNick() *string
	SetChildUserId(v int64) *ModifyAccountRelationRequest
	GetChildUserId() *int64
	SetParentUserId(v int64) *ModifyAccountRelationRequest
	GetParentUserId() *int64
	SetPermissionCodes(v []*string) *ModifyAccountRelationRequest
	GetPermissionCodes() []*string
	SetRelationId(v int64) *ModifyAccountRelationRequest
	GetRelationId() *int64
	SetRelationOperation(v string) *ModifyAccountRelationRequest
	GetRelationOperation() *string
	SetRelationType(v string) *ModifyAccountRelationRequest
	GetRelationType() *string
	SetRequestId(v string) *ModifyAccountRelationRequest
	GetRequestId() *string
	SetRoleCodes(v []*string) *ModifyAccountRelationRequest
	GetRoleCodes() []*string
}

type ModifyAccountRelationRequest struct {
	// The display name, which is displayed on the page to clarify the account usage scenarios.
	//
	// example:
	//
	// User nickname
	ChildNick *string `json:"ChildNick,omitempty" xml:"ChildNick,omitempty"`
	// The Alibaba Cloud account UID of the linked account.
	//
	// example:
	//
	// 1512996702208737
	ChildUserId *int64 `json:"ChildUserId,omitempty" xml:"ChildUserId,omitempty"`
	// The Alibaba Cloud UID of the main account.
	//
	// example:
	//
	// 1738376485192612
	ParentUserId *int64 `json:"ParentUserId,omitempty" xml:"ParentUserId,omitempty"`
	// The permissions that can be updated. Valid values:
	//
	// - SYNCHRONIZE_FINANCE_IDENTITY: Allows synchronizing the credit-based payment identity to the linked account.
	//
	// - SYNCHRONIZE_FINANCE_DISCOUNT_POLICY_TO_TARGET: Allows synchronizing discounts to the linked account.
	//
	// - FORBID_WITHDRAW_CASH: Prohibits the linked account from withdrawing the balance.
	//
	// - FORBID_MANAGE_INVOICE: Prohibits the linked account from managing invoices.
	//
	// - CHECK_FINANCE_INFO: Allows viewing the account linking information.
	//
	// - MANAGE_TARGET_INVOICE: Allows managing invoices of the target account.
	//
	// - CHECK_TARGET_CONSUMPTION: Allows viewing the consumption information of the linked account.
	//
	// example:
	//
	// ["SYNCHRONIZE_FINANCE_IDENTITY"]
	PermissionCodes []*string `json:"PermissionCodes,omitempty" xml:"PermissionCodes,omitempty" type:"Repeated"`
	// The relationship ID. Obtain the value from the relationId field returned by the QueryRelationList operation.
	//
	// example:
	//
	// 51463
	RelationId *int64 `json:"RelationId,omitempty" xml:"RelationId,omitempty"`
	// The update action. Valid values:
	//
	// - ADD: add
	//
	// - DELETE: delete
	//
	// This parameter is required.
	//
	// example:
	//
	// ADD
	RelationOperation *string `json:"RelationOperation,omitempty" xml:"RelationOperation,omitempty"`
	// The relationship type. Currently, only enterprise_group is supported.
	//
	// example:
	//
	// enterprise_group
	RelationType *string `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// The unique request ID, which is used to identify the request and facilitate troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// request_id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Role update is not currently supported.
	//
	// example:
	//
	// ["trusteeship"]
	RoleCodes []*string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty" type:"Repeated"`
}

func (s ModifyAccountRelationRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAccountRelationRequest) GoString() string {
	return s.String()
}

func (s *ModifyAccountRelationRequest) GetChildNick() *string {
	return s.ChildNick
}

func (s *ModifyAccountRelationRequest) GetChildUserId() *int64 {
	return s.ChildUserId
}

func (s *ModifyAccountRelationRequest) GetParentUserId() *int64 {
	return s.ParentUserId
}

func (s *ModifyAccountRelationRequest) GetPermissionCodes() []*string {
	return s.PermissionCodes
}

func (s *ModifyAccountRelationRequest) GetRelationId() *int64 {
	return s.RelationId
}

func (s *ModifyAccountRelationRequest) GetRelationOperation() *string {
	return s.RelationOperation
}

func (s *ModifyAccountRelationRequest) GetRelationType() *string {
	return s.RelationType
}

func (s *ModifyAccountRelationRequest) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyAccountRelationRequest) GetRoleCodes() []*string {
	return s.RoleCodes
}

func (s *ModifyAccountRelationRequest) SetChildNick(v string) *ModifyAccountRelationRequest {
	s.ChildNick = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetChildUserId(v int64) *ModifyAccountRelationRequest {
	s.ChildUserId = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetParentUserId(v int64) *ModifyAccountRelationRequest {
	s.ParentUserId = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetPermissionCodes(v []*string) *ModifyAccountRelationRequest {
	s.PermissionCodes = v
	return s
}

func (s *ModifyAccountRelationRequest) SetRelationId(v int64) *ModifyAccountRelationRequest {
	s.RelationId = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetRelationOperation(v string) *ModifyAccountRelationRequest {
	s.RelationOperation = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetRelationType(v string) *ModifyAccountRelationRequest {
	s.RelationType = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetRequestId(v string) *ModifyAccountRelationRequest {
	s.RequestId = &v
	return s
}

func (s *ModifyAccountRelationRequest) SetRoleCodes(v []*string) *ModifyAccountRelationRequest {
	s.RoleCodes = v
	return s
}

func (s *ModifyAccountRelationRequest) Validate() error {
	return dara.Validate(s)
}
