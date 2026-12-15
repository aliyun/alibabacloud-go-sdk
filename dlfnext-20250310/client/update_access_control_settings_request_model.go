// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAccessControlSettingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogVisibilityEnabled(v bool) *UpdateAccessControlSettingsRequest
	GetCatalogVisibilityEnabled() *bool
}

type UpdateAccessControlSettingsRequest struct {
	// Specifies whether Catalog visibility control is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	CatalogVisibilityEnabled *bool `json:"catalogVisibilityEnabled,omitempty" xml:"catalogVisibilityEnabled,omitempty"`
}

func (s UpdateAccessControlSettingsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAccessControlSettingsRequest) GoString() string {
	return s.String()
}

func (s *UpdateAccessControlSettingsRequest) GetCatalogVisibilityEnabled() *bool {
	return s.CatalogVisibilityEnabled
}

func (s *UpdateAccessControlSettingsRequest) SetCatalogVisibilityEnabled(v bool) *UpdateAccessControlSettingsRequest {
	s.CatalogVisibilityEnabled = &v
	return s
}

func (s *UpdateAccessControlSettingsRequest) Validate() error {
	return dara.Validate(s)
}
