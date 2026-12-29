// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateIdentityProviderSCIMRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateIdentityProviderSCIMRequestBody) *UpdateIdentityProviderSCIMRequest
	GetBody() *UpdateIdentityProviderSCIMRequestBody
}

type UpdateIdentityProviderSCIMRequest struct {
	// Submit business parameters as described in this operation. The body parameters of public APIs are mapped to backend wrappers by the gateway. Do not mix them with direct backend body wrappers.
	//
	// This parameter is required.
	Body *UpdateIdentityProviderSCIMRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateIdentityProviderSCIMRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderSCIMRequest) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderSCIMRequest) GetBody() *UpdateIdentityProviderSCIMRequestBody {
	return s.Body
}

func (s *UpdateIdentityProviderSCIMRequest) SetBody(v *UpdateIdentityProviderSCIMRequestBody) *UpdateIdentityProviderSCIMRequest {
	s.Body = v
	return s
}

func (s *UpdateIdentityProviderSCIMRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateIdentityProviderSCIMRequestBody struct {
	// When switching methods, set this parameter to JIT or SCIM based on the conflict prompt. You must also pass syncEnabled=false and confirmation. Omit this parameter for normal disabling to retain existing users.
	//
	// example:
	//
	// SCIM
	ClearSource *string `json:"clearSource,omitempty" xml:"clearSource,omitempty"`
	// Pass the summary from the conflict prompt only after confirming deletion. If the user set changes, you must confirm again. Submit the target configuration only after the cleanup task succeeds.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Confirmation *string `json:"confirmation,omitempty" xml:"confirmation,omitempty"`
	// Do not set this parameter to true during CustomSSO initialization. You can only update this parameter later by calling UpdateIdentityProviderSCIM. Determine the result based on operationStatus.
	//
	// This parameter is required.
	SyncEnabled *bool `json:"syncEnabled,omitempty" xml:"syncEnabled,omitempty"`
}

func (s UpdateIdentityProviderSCIMRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateIdentityProviderSCIMRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateIdentityProviderSCIMRequestBody) GetClearSource() *string {
	return s.ClearSource
}

func (s *UpdateIdentityProviderSCIMRequestBody) GetConfirmation() *string {
	return s.Confirmation
}

func (s *UpdateIdentityProviderSCIMRequestBody) GetSyncEnabled() *bool {
	return s.SyncEnabled
}

func (s *UpdateIdentityProviderSCIMRequestBody) SetClearSource(v string) *UpdateIdentityProviderSCIMRequestBody {
	s.ClearSource = &v
	return s
}

func (s *UpdateIdentityProviderSCIMRequestBody) SetConfirmation(v string) *UpdateIdentityProviderSCIMRequestBody {
	s.Confirmation = &v
	return s
}

func (s *UpdateIdentityProviderSCIMRequestBody) SetSyncEnabled(v bool) *UpdateIdentityProviderSCIMRequestBody {
	s.SyncEnabled = &v
	return s
}

func (s *UpdateIdentityProviderSCIMRequestBody) Validate() error {
	return dara.Validate(s)
}
