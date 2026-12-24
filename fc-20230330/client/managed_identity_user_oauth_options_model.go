// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iManagedIdentityUserOAuthOptions interface {
	dara.Model
	String() string
	GoString() string
	SetCustomParameters(v map[string]interface{}) *ManagedIdentityUserOAuthOptions
	GetCustomParameters() map[string]interface{}
	SetScopes(v []*string) *ManagedIdentityUserOAuthOptions
	GetScopes() []*string
}

type ManagedIdentityUserOAuthOptions struct {
	// Additional non-sensitive parameters passed to the OAuth provider, keyed by parameter name. Supported names and value types are defined by the provider.
	//
	// example:
	//
	// {"audience":"https://api.example.com"}
	CustomParameters map[string]interface{} `json:"customParameters" xml:"customParameters"`
	// OAuth scopes requested from this provider. Scope names and supported combinations are defined by the provider.
	//
	// example:
	//
	// ["openid","profile"]
	Scopes []*string `json:"scopes" xml:"scopes" type:"Repeated"`
}

func (s ManagedIdentityUserOAuthOptions) String() string {
	return dara.Prettify(s)
}

func (s ManagedIdentityUserOAuthOptions) GoString() string {
	return s.String()
}

func (s *ManagedIdentityUserOAuthOptions) GetCustomParameters() map[string]interface{} {
	return s.CustomParameters
}

func (s *ManagedIdentityUserOAuthOptions) GetScopes() []*string {
	return s.Scopes
}

func (s *ManagedIdentityUserOAuthOptions) SetCustomParameters(v map[string]interface{}) *ManagedIdentityUserOAuthOptions {
	s.CustomParameters = v
	return s
}

func (s *ManagedIdentityUserOAuthOptions) SetScopes(v []*string) *ManagedIdentityUserOAuthOptions {
	s.Scopes = v
	return s
}

func (s *ManagedIdentityUserOAuthOptions) Validate() error {
	return dara.Validate(s)
}
