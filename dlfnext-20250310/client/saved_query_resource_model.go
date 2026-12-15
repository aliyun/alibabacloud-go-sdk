// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSavedQueryResource interface {
	dara.Model
	String() string
	GoString() string
	SetProvider(v string) *SavedQueryResource
	GetProvider() *string
	SetSpec(v string) *SavedQueryResource
	GetSpec() *string
}

type SavedQueryResource struct {
	// The resource provider. The value is fixed to DLF.
	//
	// This parameter is required.
	//
	// example:
	//
	// DLF
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
	// The extensible Fusion tier identifier, such as standard or preview. The value cannot be empty or consist only of whitespace, and can contain up to 32 Unicode characters. The system does not verify whether the specification is enabled when saving the value.
	//
	// This parameter is required.
	//
	// example:
	//
	// standard
	Spec *string `json:"spec,omitempty" xml:"spec,omitempty"`
}

func (s SavedQueryResource) String() string {
	return dara.Prettify(s)
}

func (s SavedQueryResource) GoString() string {
	return s.String()
}

func (s *SavedQueryResource) GetProvider() *string {
	return s.Provider
}

func (s *SavedQueryResource) GetSpec() *string {
	return s.Spec
}

func (s *SavedQueryResource) SetProvider(v string) *SavedQueryResource {
	s.Provider = &v
	return s
}

func (s *SavedQueryResource) SetSpec(v string) *SavedQueryResource {
	s.Spec = &v
	return s
}

func (s *SavedQueryResource) Validate() error {
	return dara.Validate(s)
}
