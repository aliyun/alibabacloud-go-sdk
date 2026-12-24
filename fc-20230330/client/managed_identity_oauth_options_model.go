// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iManagedIdentityOAuthOptions interface {
	dara.Model
	String() string
	GoString() string
	SetCustomParameters(v map[string]interface{}) *ManagedIdentityOAuthOptions
	GetCustomParameters() map[string]interface{}
	SetScopes(v []*string) *ManagedIdentityOAuthOptions
	GetScopes() []*string
}

type ManagedIdentityOAuthOptions struct {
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
	// ["read"]
	Scopes []*string `json:"scopes" xml:"scopes" type:"Repeated"`
}

func (s ManagedIdentityOAuthOptions) String() string {
	return dara.Prettify(s)
}

func (s ManagedIdentityOAuthOptions) GoString() string {
	return s.String()
}

func (s *ManagedIdentityOAuthOptions) GetCustomParameters() map[string]interface{} {
	return s.CustomParameters
}

func (s *ManagedIdentityOAuthOptions) GetScopes() []*string {
	return s.Scopes
}

func (s *ManagedIdentityOAuthOptions) SetCustomParameters(v map[string]interface{}) *ManagedIdentityOAuthOptions {
	s.CustomParameters = v
	return s
}

func (s *ManagedIdentityOAuthOptions) SetScopes(v []*string) *ManagedIdentityOAuthOptions {
	s.Scopes = v
	return s
}

func (s *ManagedIdentityOAuthOptions) Validate() error {
	return dara.Validate(s)
}
