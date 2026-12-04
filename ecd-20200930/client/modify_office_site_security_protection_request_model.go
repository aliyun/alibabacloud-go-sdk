// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyOfficeSiteSecurityProtectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOfficeSiteIds(v []*string) *ModifyOfficeSiteSecurityProtectionRequest
	GetOfficeSiteIds() []*string
	SetSecurityProtection(v string) *ModifyOfficeSiteSecurityProtectionRequest
	GetSecurityProtection() *string
}

type ModifyOfficeSiteSecurityProtectionRequest struct {
	// The list of office network IDs.
	//
	// This parameter is required.
	OfficeSiteIds []*string `json:"OfficeSiteIds,omitempty" xml:"OfficeSiteIds,omitempty" type:"Repeated"`
	// The Network Security Protection Settings for the office network.
	//
	// This parameter is required.
	//
	// example:
	//
	// SASE
	SecurityProtection *string `json:"SecurityProtection,omitempty" xml:"SecurityProtection,omitempty"`
}

func (s ModifyOfficeSiteSecurityProtectionRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyOfficeSiteSecurityProtectionRequest) GoString() string {
	return s.String()
}

func (s *ModifyOfficeSiteSecurityProtectionRequest) GetOfficeSiteIds() []*string {
	return s.OfficeSiteIds
}

func (s *ModifyOfficeSiteSecurityProtectionRequest) GetSecurityProtection() *string {
	return s.SecurityProtection
}

func (s *ModifyOfficeSiteSecurityProtectionRequest) SetOfficeSiteIds(v []*string) *ModifyOfficeSiteSecurityProtectionRequest {
	s.OfficeSiteIds = v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionRequest) SetSecurityProtection(v string) *ModifyOfficeSiteSecurityProtectionRequest {
	s.SecurityProtection = &v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionRequest) Validate() error {
	return dara.Validate(s)
}
