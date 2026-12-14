// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelDomainVerificationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionType(v string) *CancelDomainVerificationRequest
	GetActionType() *string
	SetInstanceId(v string) *CancelDomainVerificationRequest
	GetInstanceId() *string
	SetLang(v string) *CancelDomainVerificationRequest
	GetLang() *string
	SetUserClientIp(v string) *CancelDomainVerificationRequest
	GetUserClientIp() *string
}

type CancelDomainVerificationRequest struct {
	// The type of the operation. Valid values:
	//
	// - **DOMAINAUDIT**: Domain name audit.
	//
	// - **AUDITCONTACT**: Contact audit.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUDITCONTACT
	ActionType *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	// The ID of the domain name instance. You can obtain the ID by calling the [QueryDomainList](https://help.aliyun.com/document_detail/67712.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// S2019270W570xxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The language of the error message returned by the API operation. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// Default value: **en**.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The user IP address. You can set this parameter to **127.0.0.1**.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
}

func (s CancelDomainVerificationRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelDomainVerificationRequest) GoString() string {
	return s.String()
}

func (s *CancelDomainVerificationRequest) GetActionType() *string {
	return s.ActionType
}

func (s *CancelDomainVerificationRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CancelDomainVerificationRequest) GetLang() *string {
	return s.Lang
}

func (s *CancelDomainVerificationRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *CancelDomainVerificationRequest) SetActionType(v string) *CancelDomainVerificationRequest {
	s.ActionType = &v
	return s
}

func (s *CancelDomainVerificationRequest) SetInstanceId(v string) *CancelDomainVerificationRequest {
	s.InstanceId = &v
	return s
}

func (s *CancelDomainVerificationRequest) SetLang(v string) *CancelDomainVerificationRequest {
	s.Lang = &v
	return s
}

func (s *CancelDomainVerificationRequest) SetUserClientIp(v string) *CancelDomainVerificationRequest {
	s.UserClientIp = &v
	return s
}

func (s *CancelDomainVerificationRequest) Validate() error {
	return dara.Validate(s)
}
