// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAccountRelationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChildNick(v string) *AddAccountRelationRequest
	GetChildNick() *string
	SetChildUserId(v int64) *AddAccountRelationRequest
	GetChildUserId() *int64
	SetParentUserId(v int64) *AddAccountRelationRequest
	GetParentUserId() *int64
	SetPermissionCodes(v []*string) *AddAccountRelationRequest
	GetPermissionCodes() []*string
	SetRelationType(v string) *AddAccountRelationRequest
	GetRelationType() *string
	SetRequestId(v string) *AddAccountRelationRequest
	GetRequestId() *string
	SetRoleCodes(v []*string) *AddAccountRelationRequest
	GetRoleCodes() []*string
}

type AddAccountRelationRequest struct {
	// The display name. It is displayed on the page to help identify the scenarios of the account.
	//
	// example:
	//
	// Project xxx
	ChildNick *string `json:"ChildNick,omitempty" xml:"ChildNick,omitempty"`
	// The Alibaba Cloud account UID of the linked account.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1512996702208737
	ChildUserId *int64 `json:"ChildUserId,omitempty" xml:"ChildUserId,omitempty"`
	// The Alibaba Cloud UID of the main account.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1738376485192612
	ParentUserId *int64 `json:"ParentUserId,omitempty" xml:"ParentUserId,omitempty"`
	// The permissions granted to the linked account. Valid values:
	//
	// - SYNCHRONIZE_FINANCE_IDENTITY: Allows the synchronization of the credit-based payment identity to the associated account.
	//
	// - SYNCHRONIZE_FINANCE_DISCOUNT_POLICY_TO_TARGET: Allows the synchronization of discounts to the associated account.
	//
	// - FORBID_WITHDRAW_CASH: Prohibits the associated account from withdrawing cash from the account balance.
	//
	// - FORBID_MANAGE_INVOICE: Prohibits the associated account from managing invoices.
	//
	// - CHECK_FINANCE_INFO: Allows viewing the account linking information.
	//
	// - MANAGE_TARGET_INVOICE: Allows managing invoices of the associated account.
	//
	// - CHECK_TARGET_CONSUMPTION: Allows viewing the consumption information of the associated account.
	//
	// example:
	//
	// ["SYNCHRONIZE_FINANCE_IDENTITY"]
	PermissionCodes []*string `json:"PermissionCodes,omitempty" xml:"PermissionCodes,omitempty" type:"Repeated"`
	// The relationship type. Valid values: enterprise_group.
	//
	// This parameter is required.
	//
	// example:
	//
	// enterprise_group
	RelationType *string `json:"RelationType,omitempty" xml:"RelationType,omitempty"`
	// The unique identifier of the request. It is used to mark a request and facilitate troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// 32324242444
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The role granted to the linked account. Currently, only the finance trusteeship role (trusteeship) is supported.
	//
	// example:
	//
	// ["trusteeship"]
	RoleCodes []*string `json:"RoleCodes,omitempty" xml:"RoleCodes,omitempty" type:"Repeated"`
}

func (s AddAccountRelationRequest) String() string {
	return dara.Prettify(s)
}

func (s AddAccountRelationRequest) GoString() string {
	return s.String()
}

func (s *AddAccountRelationRequest) GetChildNick() *string {
	return s.ChildNick
}

func (s *AddAccountRelationRequest) GetChildUserId() *int64 {
	return s.ChildUserId
}

func (s *AddAccountRelationRequest) GetParentUserId() *int64 {
	return s.ParentUserId
}

func (s *AddAccountRelationRequest) GetPermissionCodes() []*string {
	return s.PermissionCodes
}

func (s *AddAccountRelationRequest) GetRelationType() *string {
	return s.RelationType
}

func (s *AddAccountRelationRequest) GetRequestId() *string {
	return s.RequestId
}

func (s *AddAccountRelationRequest) GetRoleCodes() []*string {
	return s.RoleCodes
}

func (s *AddAccountRelationRequest) SetChildNick(v string) *AddAccountRelationRequest {
	s.ChildNick = &v
	return s
}

func (s *AddAccountRelationRequest) SetChildUserId(v int64) *AddAccountRelationRequest {
	s.ChildUserId = &v
	return s
}

func (s *AddAccountRelationRequest) SetParentUserId(v int64) *AddAccountRelationRequest {
	s.ParentUserId = &v
	return s
}

func (s *AddAccountRelationRequest) SetPermissionCodes(v []*string) *AddAccountRelationRequest {
	s.PermissionCodes = v
	return s
}

func (s *AddAccountRelationRequest) SetRelationType(v string) *AddAccountRelationRequest {
	s.RelationType = &v
	return s
}

func (s *AddAccountRelationRequest) SetRequestId(v string) *AddAccountRelationRequest {
	s.RequestId = &v
	return s
}

func (s *AddAccountRelationRequest) SetRoleCodes(v []*string) *AddAccountRelationRequest {
	s.RoleCodes = v
	return s
}

func (s *AddAccountRelationRequest) Validate() error {
	return dara.Validate(s)
}
