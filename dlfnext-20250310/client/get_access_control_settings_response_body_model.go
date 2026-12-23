// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAccessControlSettingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCanManage(v bool) *GetAccessControlSettingsResponseBody
	GetCanManage() *bool
	SetCatalogVisibilityEnabled(v bool) *GetAccessControlSettingsResponseBody
	GetCatalogVisibilityEnabled() *bool
}

type GetAccessControlSettingsResponseBody struct {
	// Indicates whether the current caller has permissions to update the tenant access control settings. A value of true indicates that the caller has the permissions, and a value of false indicates that the caller does not.
	CanManage *bool `json:"canManage,omitempty" xml:"canManage,omitempty"`
	// Indicates whether catalog visibility control is enabled. A value of true indicates that it is enabled, and a value of false indicates that it is disabled.
	CatalogVisibilityEnabled *bool `json:"catalogVisibilityEnabled,omitempty" xml:"catalogVisibilityEnabled,omitempty"`
}

func (s GetAccessControlSettingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAccessControlSettingsResponseBody) GoString() string {
	return s.String()
}

func (s *GetAccessControlSettingsResponseBody) GetCanManage() *bool {
	return s.CanManage
}

func (s *GetAccessControlSettingsResponseBody) GetCatalogVisibilityEnabled() *bool {
	return s.CatalogVisibilityEnabled
}

func (s *GetAccessControlSettingsResponseBody) SetCanManage(v bool) *GetAccessControlSettingsResponseBody {
	s.CanManage = &v
	return s
}

func (s *GetAccessControlSettingsResponseBody) SetCatalogVisibilityEnabled(v bool) *GetAccessControlSettingsResponseBody {
	s.CatalogVisibilityEnabled = &v
	return s
}

func (s *GetAccessControlSettingsResponseBody) Validate() error {
	return dara.Validate(s)
}
