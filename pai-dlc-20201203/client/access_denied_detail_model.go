// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAccessDeniedDetail interface {
	dara.Model
	String() string
	GoString() string
	SetAuthAction(v string) *AccessDeniedDetail
	GetAuthAction() *string
	SetAuthPrincipalDisplayName(v string) *AccessDeniedDetail
	GetAuthPrincipalDisplayName() *string
	SetAuthPrincipalOwnerId(v string) *AccessDeniedDetail
	GetAuthPrincipalOwnerId() *string
	SetAuthPrincipalType(v string) *AccessDeniedDetail
	GetAuthPrincipalType() *string
	SetEncodedDiagnosticMessage(v string) *AccessDeniedDetail
	GetEncodedDiagnosticMessage() *string
	SetNoPermissionType(v string) *AccessDeniedDetail
	GetNoPermissionType() *string
	SetPolicyType(v string) *AccessDeniedDetail
	GetPolicyType() *string
}

type AccessDeniedDetail struct {
	// The denied RAM action.
	//
	// example:
	//
	// paidlc:GetPaiDashboard
	AuthAction *string `json:"AuthAction,omitempty" xml:"AuthAction,omitempty"`
	// The display name of the authentication principal.
	//
	// example:
	//
	// 201432896739125508
	AuthPrincipalDisplayName *string `json:"AuthPrincipalDisplayName,omitempty" xml:"AuthPrincipalDisplayName,omitempty"`
	// The Alibaba Cloud account ID of the authentication principal.
	//
	// example:
	//
	// 1204093482560110
	AuthPrincipalOwnerId *string `json:"AuthPrincipalOwnerId,omitempty" xml:"AuthPrincipalOwnerId,omitempty"`
	// The authentication principal type.
	//
	// example:
	//
	// SubUser
	AuthPrincipalType *string `json:"AuthPrincipalType,omitempty" xml:"AuthPrincipalType,omitempty"`
	// The encoded diagnostic message.
	//
	// example:
	//
	// AQIBIAAA
	EncodedDiagnosticMessage *string `json:"EncodedDiagnosticMessage,omitempty" xml:"EncodedDiagnosticMessage,omitempty"`
	// The permission denial type.
	//
	// example:
	//
	// ImplicitDeny
	NoPermissionType *string `json:"NoPermissionType,omitempty" xml:"NoPermissionType,omitempty"`
	// The hit policy type.
	//
	// example:
	//
	// AccountLevelIdentityBasedPolicy
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
}

func (s AccessDeniedDetail) String() string {
	return dara.Prettify(s)
}

func (s AccessDeniedDetail) GoString() string {
	return s.String()
}

func (s *AccessDeniedDetail) GetAuthAction() *string {
	return s.AuthAction
}

func (s *AccessDeniedDetail) GetAuthPrincipalDisplayName() *string {
	return s.AuthPrincipalDisplayName
}

func (s *AccessDeniedDetail) GetAuthPrincipalOwnerId() *string {
	return s.AuthPrincipalOwnerId
}

func (s *AccessDeniedDetail) GetAuthPrincipalType() *string {
	return s.AuthPrincipalType
}

func (s *AccessDeniedDetail) GetEncodedDiagnosticMessage() *string {
	return s.EncodedDiagnosticMessage
}

func (s *AccessDeniedDetail) GetNoPermissionType() *string {
	return s.NoPermissionType
}

func (s *AccessDeniedDetail) GetPolicyType() *string {
	return s.PolicyType
}

func (s *AccessDeniedDetail) SetAuthAction(v string) *AccessDeniedDetail {
	s.AuthAction = &v
	return s
}

func (s *AccessDeniedDetail) SetAuthPrincipalDisplayName(v string) *AccessDeniedDetail {
	s.AuthPrincipalDisplayName = &v
	return s
}

func (s *AccessDeniedDetail) SetAuthPrincipalOwnerId(v string) *AccessDeniedDetail {
	s.AuthPrincipalOwnerId = &v
	return s
}

func (s *AccessDeniedDetail) SetAuthPrincipalType(v string) *AccessDeniedDetail {
	s.AuthPrincipalType = &v
	return s
}

func (s *AccessDeniedDetail) SetEncodedDiagnosticMessage(v string) *AccessDeniedDetail {
	s.EncodedDiagnosticMessage = &v
	return s
}

func (s *AccessDeniedDetail) SetNoPermissionType(v string) *AccessDeniedDetail {
	s.NoPermissionType = &v
	return s
}

func (s *AccessDeniedDetail) SetPolicyType(v string) *AccessDeniedDetail {
	s.PolicyType = &v
	return s
}

func (s *AccessDeniedDetail) Validate() error {
	return dara.Validate(s)
}
