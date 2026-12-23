// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAtiAgentRegisterInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) *SubmitAtiAgentRegisterInfoResponseBody
	GetAccessDeniedDetail() *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail
	SetRequestId(v string) *SubmitAtiAgentRegisterInfoResponseBody
	GetRequestId() *string
	SetStatus(v bool) *SubmitAtiAgentRegisterInfoResponseBody
	GetStatus() *bool
}

type SubmitAtiAgentRegisterInfoResponseBody struct {
	// The detailed information about the access denial. This field is returned only when RAM authentication fails.
	AccessDeniedDetail *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty" type:"Struct"`
	// The unique request ID.
	//
	// example:
	//
	// 6856BCF6-11D6-4D7E-AC53-FD579933522B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The agent status. Valid values:
	//
	// - Draft: The agent registration form is being filled out and has not been officially submitted. In the draft status, only modification and detail viewing operations are supported.
	//
	// - Private CA Pending Issuance: The agent registration has been officially submitted. Alibaba Cloud has completed the ACME DNS-01 pre-check and submitted the registration information and generated DNS records to CNNIC. The system is waiting for CNNIC to approve the application, issue the private CA, and complete the TL sealing.
	//
	// - DNS Pending Verification: CNNIC has approved the application, issued the private CA certificate, and completed the TL sealing, but the user\"s DNS records have not been verified. The system is waiting for the user to add the corresponding DNS records in the domain name resolution and complete the verification.
	//
	// - Active: All processes are completed. The private CA certificate has been issued, the TL has been sealed, and the DNS records have been verified. The agent is activated and can be discovered and trusted by the entire network.
	//
	// - Expired: The agent identity certificate has expired, and the user has not updated the certificate within the validity period.
	//
	// - Revoked: The agent certificate has been revoked, the DNS records have been cleared, and the agent cannot be discovered or trusted. This status cannot be reverted to Active.
	//
	// example:
	//
	// Private CA Pending Issuance
	Status *bool `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SubmitAtiAgentRegisterInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitAtiAgentRegisterInfoResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) GetAccessDeniedDetail() *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	return s.AccessDeniedDetail
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) GetStatus() *bool {
	return s.Status
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) SetAccessDeniedDetail(v *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) *SubmitAtiAgentRegisterInfoResponseBody {
	s.AccessDeniedDetail = v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) SetRequestId(v string) *SubmitAtiAgentRegisterInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) SetStatus(v bool) *SubmitAtiAgentRegisterInfoResponseBody {
	s.Status = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBody) Validate() error {
	if s.AccessDeniedDetail != nil {
		if err := s.AccessDeniedDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail struct {
	// The unauthorized operation that was attempted.
	//
	// example:
	//
	// AddRspDomainServerHoldStatusForGateway
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The display name of the authorized principal.
	//
	// example:
	//
	// 2015555733387XXXX
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The ID of the authorized principal owner.
	//
	// example:
	//
	// 10469733312XXX
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The identity type.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded full diagnostic message.
	//
	// example:
	//
	// AQEAAAAAaNIARXXXXUQwNjE0LUQzN0XXXXVEQy1BQzExLTMzXXXXNTkxRjk1Ng==
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The cause of the authentication failure. Valid values:
	//
	// - ExplicitDeny: Explicitly denied.
	//
	// - ImplicitDeny: Implicitly denied.
	//
	// example:
	//
	// ImplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The policy type.
	//
	// example:
	//
	// DlpSend
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetAuthAction(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetAuthPrincipalType(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetNoPermissionType(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) SetPolicyType(v string) *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *SubmitAtiAgentRegisterInfoResponseBodyAccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
