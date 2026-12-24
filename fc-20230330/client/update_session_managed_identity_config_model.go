// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionManagedIdentityConfig interface {
	dara.Model
	String() string
	GoString() string
	SetOauth(v *UpdateSessionManagedIdentityOAuthConfig) *UpdateSessionManagedIdentityConfig
	GetOauth() *UpdateSessionManagedIdentityOAuthConfig
}

type UpdateSessionManagedIdentityConfig struct {
	// The OAuth provider option tables and user identity to update. Omitted tables retain their current values. Empty objects clear them. Non-empty objects replace the corresponding table.
	//
	// example:
	//
	// {"m2mOptions":{},"userId":"user-12345"}
	Oauth *UpdateSessionManagedIdentityOAuthConfig `json:"oauth,omitempty" xml:"oauth,omitempty"`
}

func (s UpdateSessionManagedIdentityConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionManagedIdentityConfig) GoString() string {
	return s.String()
}

func (s *UpdateSessionManagedIdentityConfig) GetOauth() *UpdateSessionManagedIdentityOAuthConfig {
	return s.Oauth
}

func (s *UpdateSessionManagedIdentityConfig) SetOauth(v *UpdateSessionManagedIdentityOAuthConfig) *UpdateSessionManagedIdentityConfig {
	s.Oauth = v
	return s
}

func (s *UpdateSessionManagedIdentityConfig) Validate() error {
	if s.Oauth != nil {
		if err := s.Oauth.Validate(); err != nil {
			return err
		}
	}
	return nil
}
