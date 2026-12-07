// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOfficeSiteBindAdminRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOfficeSiteId(v string) *GetOfficeSiteBindAdminRequest
	GetOfficeSiteId() *string
	SetOfficeSiteRegion(v string) *GetOfficeSiteBindAdminRequest
	GetOfficeSiteRegion() *string
}

type GetOfficeSiteBindAdminRequest struct {
	// The workspace ID.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The workspace region.
	//
	// example:
	//
	// cn-hangzhou
	OfficeSiteRegion *string `json:"OfficeSiteRegion,omitempty" xml:"OfficeSiteRegion,omitempty"`
}

func (s GetOfficeSiteBindAdminRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOfficeSiteBindAdminRequest) GoString() string {
	return s.String()
}

func (s *GetOfficeSiteBindAdminRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *GetOfficeSiteBindAdminRequest) GetOfficeSiteRegion() *string {
	return s.OfficeSiteRegion
}

func (s *GetOfficeSiteBindAdminRequest) SetOfficeSiteId(v string) *GetOfficeSiteBindAdminRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *GetOfficeSiteBindAdminRequest) SetOfficeSiteRegion(v string) *GetOfficeSiteBindAdminRequest {
	s.OfficeSiteRegion = &v
	return s
}

func (s *GetOfficeSiteBindAdminRequest) Validate() error {
	return dara.Validate(s)
}
