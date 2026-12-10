// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOIDCProviderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIds(v string) *UpdateOIDCProviderRequest
	GetClientIds() *string
	SetCustomConditionClaims(v string) *UpdateOIDCProviderRequest
	GetCustomConditionClaims() *string
	SetIssuanceLimitTime(v int64) *UpdateOIDCProviderRequest
	GetIssuanceLimitTime() *int64
	SetNewDescription(v string) *UpdateOIDCProviderRequest
	GetNewDescription() *string
	SetOIDCProviderName(v string) *UpdateOIDCProviderRequest
	GetOIDCProviderName() *string
}

type UpdateOIDCProviderRequest struct {
	// The client IDs. Separate multiple client IDs with commas (,).
	//
	// Format: The client ID can contain letters, digits, and the following special characters: `.-_:/`. It cannot start with a special character.
	//
	// Length: A single client ID can be up to 128 characters in length.
	//
	// > If you specify this parameter, all existing client IDs of the OIDC IdP are replaced. To add or delete a single client ID, use AddClientIdToOIDCProvider or RemoveClientIdFromOIDCProvider. For more information, see [AddClientIdToOIDCProvider](https://help.aliyun.com/document_detail/332057.html) or [RemoveClientIdFromOIDCProvider](https://help.aliyun.com/document_detail/332058.html).
	//
	// example:
	//
	// 498469743454717****
	ClientIds *string `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
	// The custom claims used as conditions for the RAM access policy during subsequent role assumption. The value is a JSON array. Each element contains the Name (claim name) and Format (claim format) fields. Valid values for Format: string and array. You can specify up to 10 claims, and the claim names must be unique.
	//
	// Claim name: The name can contain letters, digits, and the special characters `.`, `_`, and `-`. The name can be up to 128 characters in length. The following reserved names are not supported: iss, aud, sub, exp, iat, nbf, and nonce.
	//
	// Claim format: Valid values are string and array.
	//
	// example:
	//
	// [{"Name":"groups","Format":"array"},{"Name":"department","Format":"string"}]
	CustomConditionClaims *string `json:"CustomConditionClaims,omitempty" xml:"CustomConditionClaims,omitempty"`
	// The earliest allowed issuance time for ID tokens issued by the external IdP. If the time elapsed since the value of the `iat` field in the ID token exceeds this value, the request is rejected.
	//
	// Unit: hours. Valid values: 1 to 168.
	//
	// example:
	//
	// 6
	IssuanceLimitTime *int64 `json:"IssuanceLimitTime,omitempty" xml:"IssuanceLimitTime,omitempty"`
	// The description of the OIDC IdP.
	//
	// Length: The description can be up to 256 characters in length.
	//
	// example:
	//
	// This is a new OIDC Provider.
	NewDescription *string `json:"NewDescription,omitempty" xml:"NewDescription,omitempty"`
	// The name of the OIDC IdP.
	//
	// example:
	//
	// TestOIDCProvider
	OIDCProviderName *string `json:"OIDCProviderName,omitempty" xml:"OIDCProviderName,omitempty"`
}

func (s UpdateOIDCProviderRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateOIDCProviderRequest) GoString() string {
	return s.String()
}

func (s *UpdateOIDCProviderRequest) GetClientIds() *string {
	return s.ClientIds
}

func (s *UpdateOIDCProviderRequest) GetCustomConditionClaims() *string {
	return s.CustomConditionClaims
}

func (s *UpdateOIDCProviderRequest) GetIssuanceLimitTime() *int64 {
	return s.IssuanceLimitTime
}

func (s *UpdateOIDCProviderRequest) GetNewDescription() *string {
	return s.NewDescription
}

func (s *UpdateOIDCProviderRequest) GetOIDCProviderName() *string {
	return s.OIDCProviderName
}

func (s *UpdateOIDCProviderRequest) SetClientIds(v string) *UpdateOIDCProviderRequest {
	s.ClientIds = &v
	return s
}

func (s *UpdateOIDCProviderRequest) SetCustomConditionClaims(v string) *UpdateOIDCProviderRequest {
	s.CustomConditionClaims = &v
	return s
}

func (s *UpdateOIDCProviderRequest) SetIssuanceLimitTime(v int64) *UpdateOIDCProviderRequest {
	s.IssuanceLimitTime = &v
	return s
}

func (s *UpdateOIDCProviderRequest) SetNewDescription(v string) *UpdateOIDCProviderRequest {
	s.NewDescription = &v
	return s
}

func (s *UpdateOIDCProviderRequest) SetOIDCProviderName(v string) *UpdateOIDCProviderRequest {
	s.OIDCProviderName = &v
	return s
}

func (s *UpdateOIDCProviderRequest) Validate() error {
	return dara.Validate(s)
}
