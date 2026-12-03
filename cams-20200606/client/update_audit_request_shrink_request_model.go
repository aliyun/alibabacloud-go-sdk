// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAuditRequestShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuditRecordShrink(v string) *UpdateAuditRequestShrinkRequest
	GetAuditRecordShrink() *string
	SetAuditResult(v string) *UpdateAuditRequestShrinkRequest
	GetAuditResult() *string
	SetCustSpaceId(v string) *UpdateAuditRequestShrinkRequest
	GetCustSpaceId() *string
	SetOwnerId(v int64) *UpdateAuditRequestShrinkRequest
	GetOwnerId() *int64
	SetRequestNo(v string) *UpdateAuditRequestShrinkRequest
	GetRequestNo() *string
	SetResourceOwnerAccount(v string) *UpdateAuditRequestShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateAuditRequestShrinkRequest
	GetResourceOwnerId() *int64
}

type UpdateAuditRequestShrinkRequest struct {
	// The Viber audit items.
	//
	// This parameter is required.
	AuditRecordShrink *string `json:"AuditRecord,omitempty" xml:"AuditRecord,omitempty"`
	// The audit result.
	//
	// example:
	//
	// unAudit
	AuditResult *string `json:"AuditResult,omitempty" xml:"AuditResult,omitempty"`
	// The space ID or instance ID of the ISV sub-customer. This is the channel ID. You can view it on the [Channel Management](https://chatapp.console.aliyun.com/ChannelsManagement) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// cams-8pi**urn5s
	CustSpaceId *string `json:"CustSpaceId,omitempty" xml:"CustSpaceId,omitempty"`
	// example:
	//
	// 1500111740532860
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The request number to update.
	//
	// This parameter is required.
	//
	// example:
	//
	// 114624518**5956096
	RequestNo *string `json:"RequestNo,omitempty" xml:"RequestNo,omitempty"`
	// example:
	//
	// user1@example.com\"
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// example:
	//
	// 1577495724967111
	ResourceOwnerId *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s UpdateAuditRequestShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAuditRequestShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateAuditRequestShrinkRequest) GetAuditRecordShrink() *string {
	return s.AuditRecordShrink
}

func (s *UpdateAuditRequestShrinkRequest) GetAuditResult() *string {
	return s.AuditResult
}

func (s *UpdateAuditRequestShrinkRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *UpdateAuditRequestShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateAuditRequestShrinkRequest) GetRequestNo() *string {
	return s.RequestNo
}

func (s *UpdateAuditRequestShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateAuditRequestShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateAuditRequestShrinkRequest) SetAuditRecordShrink(v string) *UpdateAuditRequestShrinkRequest {
	s.AuditRecordShrink = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) SetAuditResult(v string) *UpdateAuditRequestShrinkRequest {
	s.AuditResult = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) SetCustSpaceId(v string) *UpdateAuditRequestShrinkRequest {
	s.CustSpaceId = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) SetOwnerId(v int64) *UpdateAuditRequestShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) SetRequestNo(v string) *UpdateAuditRequestShrinkRequest {
	s.RequestNo = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) SetResourceOwnerAccount(v string) *UpdateAuditRequestShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) SetResourceOwnerId(v int64) *UpdateAuditRequestShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateAuditRequestShrinkRequest) Validate() error {
	return dara.Validate(s)
}
