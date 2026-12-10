// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOIDCProviderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIds(v string) *CreateOIDCProviderRequest
	GetClientIds() *string
	SetCustomConditionClaims(v string) *CreateOIDCProviderRequest
	GetCustomConditionClaims() *string
	SetDescription(v string) *CreateOIDCProviderRequest
	GetDescription() *string
	SetFingerprints(v string) *CreateOIDCProviderRequest
	GetFingerprints() *string
	SetIssuanceLimitTime(v int64) *CreateOIDCProviderRequest
	GetIssuanceLimitTime() *int64
	SetIssuerUrl(v string) *CreateOIDCProviderRequest
	GetIssuerUrl() *string
	SetOIDCProviderName(v string) *CreateOIDCProviderRequest
	GetOIDCProviderName() *string
}

type CreateOIDCProviderRequest struct {
	// The client IDs. The IDs are provided by the external IdP. Separate multiple client IDs with commas (,).
	//
	// Format: A client ID can contain letters, digits, and special characters such as periods (.), hyphens (-), underscores (_), colons (:), and forward slashes (/). It cannot start with a special character.
	//
	// Length: A single client ID can be up to 128 characters in length.
	//
	// example:
	//
	// 498469743454717****
	ClientIds *string `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
	// The custom claims that are used as conditions for the Resource Access Management (RAM) access policy during subsequent role assumption. The value is a JSON array. Each element contains the Name (claim name) and Format (claim format) fields. You can specify up to 10 claims, and the claim names must be unique.
	//
	// Claim name: The name can contain letters, digits, and special characters such as periods (.), underscores (_), and hyphens (-). The name can be up to 128 characters in length. The following reserved names are not supported: iss, aud, sub, exp, iat, nbf, and nonce.
	//
	// Claim format: Valid values: string and array.
	//
	// example:
	//
	// [{"Name":"groups","Format":"array"},{"Name":"department","Format":"string"}]
	CustomConditionClaims *string `json:"CustomConditionClaims,omitempty" xml:"CustomConditionClaims,omitempty"`
	// The description of the OIDC IdP.
	//
	// Length: The description can be up to 256 characters in length.
	//
	// example:
	//
	// This is an OIDC Provider.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The verification fingerprints of the HTTPS CA certificate. The fingerprints are provided by the external IdP. Separate multiple fingerprints with commas (,).
	//
	//
	// Format: A fingerprint can contain only letters and digits.
	//
	// Length: A single fingerprint can be up to 128 characters in length.
	//
	// example:
	//
	// 902ef2deeb3c5b13ea4c3d5193629309e231****
	Fingerprints *string `json:"Fingerprints,omitempty" xml:"Fingerprints,omitempty"`
	// The earliest allowed issuance time for the external IdP to issue an ID token. If the difference between the current time and the `iat` field in the ID token exceeds this value, the request is rejected.
	//
	// Unit: hours. Valid values: 1 to 168.
	//
	// example:
	//
	// 6
	IssuanceLimitTime *int64 `json:"IssuanceLimitTime,omitempty" xml:"IssuanceLimitTime,omitempty"`
	// The issuer URL. The URL is provided by the external IdP and must be unique within the same Alibaba Cloud account.
	//
	// Format: The URL must start with `https` and conform to the standard URL format. It cannot contain query parameters (identified by `?`), fragments (identified by `#`), or logon information (identified by `@`).
	//
	// Length: The URL can be up to 255 characters in length.
	//
	// example:
	//
	// https://xxxxxx.example.com
	IssuerUrl *string `json:"IssuerUrl,omitempty" xml:"IssuerUrl,omitempty"`
	// The name of the OIDC IdP.
	//
	// Format: The name can contain letters, digits, and special characters such as periods (.), hyphens (-), and underscores (_). It cannot start or end with a special character.
	//
	// Length: The name can be up to 128 characters in length.
	//
	// example:
	//
	// TestOIDCProvider
	OIDCProviderName *string `json:"OIDCProviderName,omitempty" xml:"OIDCProviderName,omitempty"`
}

func (s CreateOIDCProviderRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOIDCProviderRequest) GoString() string {
	return s.String()
}

func (s *CreateOIDCProviderRequest) GetClientIds() *string {
	return s.ClientIds
}

func (s *CreateOIDCProviderRequest) GetCustomConditionClaims() *string {
	return s.CustomConditionClaims
}

func (s *CreateOIDCProviderRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateOIDCProviderRequest) GetFingerprints() *string {
	return s.Fingerprints
}

func (s *CreateOIDCProviderRequest) GetIssuanceLimitTime() *int64 {
	return s.IssuanceLimitTime
}

func (s *CreateOIDCProviderRequest) GetIssuerUrl() *string {
	return s.IssuerUrl
}

func (s *CreateOIDCProviderRequest) GetOIDCProviderName() *string {
	return s.OIDCProviderName
}

func (s *CreateOIDCProviderRequest) SetClientIds(v string) *CreateOIDCProviderRequest {
	s.ClientIds = &v
	return s
}

func (s *CreateOIDCProviderRequest) SetCustomConditionClaims(v string) *CreateOIDCProviderRequest {
	s.CustomConditionClaims = &v
	return s
}

func (s *CreateOIDCProviderRequest) SetDescription(v string) *CreateOIDCProviderRequest {
	s.Description = &v
	return s
}

func (s *CreateOIDCProviderRequest) SetFingerprints(v string) *CreateOIDCProviderRequest {
	s.Fingerprints = &v
	return s
}

func (s *CreateOIDCProviderRequest) SetIssuanceLimitTime(v int64) *CreateOIDCProviderRequest {
	s.IssuanceLimitTime = &v
	return s
}

func (s *CreateOIDCProviderRequest) SetIssuerUrl(v string) *CreateOIDCProviderRequest {
	s.IssuerUrl = &v
	return s
}

func (s *CreateOIDCProviderRequest) SetOIDCProviderName(v string) *CreateOIDCProviderRequest {
	s.OIDCProviderName = &v
	return s
}

func (s *CreateOIDCProviderRequest) Validate() error {
	return dara.Validate(s)
}
