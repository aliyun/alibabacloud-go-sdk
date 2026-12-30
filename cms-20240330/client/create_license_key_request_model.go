// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLicenseKeyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateLicenseKeyRequest
	GetDescription() *string
	SetKeyName(v string) *CreateLicenseKeyRequest
	GetKeyName() *string
}

type CreateLicenseKeyRequest struct {
	// The purpose description of the collection credential. The description can be up to 256 characters in length. The server removes leading and trailing whitespace. A blank description is treated as not provided.
	//
	// example:
	//
	// Application collection credential
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the collection credential. The name is case-sensitive and must be 1 to 32 characters in length. It can contain only letters, digits, underscores (_), and hyphens (-). Only system_initial indicates the initial system credential. initial and default can be used as regular names.
	//
	// This parameter is required.
	//
	// example:
	//
	// prod01
	KeyName *string `json:"keyName,omitempty" xml:"keyName,omitempty"`
}

func (s CreateLicenseKeyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLicenseKeyRequest) GoString() string {
	return s.String()
}

func (s *CreateLicenseKeyRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLicenseKeyRequest) GetKeyName() *string {
	return s.KeyName
}

func (s *CreateLicenseKeyRequest) SetDescription(v string) *CreateLicenseKeyRequest {
	s.Description = &v
	return s
}

func (s *CreateLicenseKeyRequest) SetKeyName(v string) *CreateLicenseKeyRequest {
	s.KeyName = &v
	return s
}

func (s *CreateLicenseKeyRequest) Validate() error {
	return dara.Validate(s)
}
