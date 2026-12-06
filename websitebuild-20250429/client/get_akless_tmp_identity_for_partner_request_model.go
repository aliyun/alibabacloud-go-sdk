// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAklessTmpIdentityForPartnerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppCode(v string) *GetAklessTmpIdentityForPartnerRequest
	GetAppCode() *string
	SetRoleCode(v string) *GetAklessTmpIdentityForPartnerRequest
	GetRoleCode() *string
}

type GetAklessTmpIdentityForPartnerRequest struct {
	// The source system code, which can be omitted. This field is reserved for future extensions. Currently, the credential retrieval role is selected based on RoleCode.
	//
	// example:
	//
	// clouddream
	AppCode *string `json:"AppCode,omitempty" xml:"AppCode,omitempty"`
	// The zero-trust role code, which is case-sensitive. The default code ai-website-clouddream-oem corresponds to the OEM role, and ai-website-clouddream-oem-provider corresponds to the OEM service provider role. Specify one code per request.
	//
	// This parameter is required.
	//
	// example:
	//
	// ai-website-clouddream-oem
	RoleCode *string `json:"RoleCode,omitempty" xml:"RoleCode,omitempty"`
}

func (s GetAklessTmpIdentityForPartnerRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAklessTmpIdentityForPartnerRequest) GoString() string {
	return s.String()
}

func (s *GetAklessTmpIdentityForPartnerRequest) GetAppCode() *string {
	return s.AppCode
}

func (s *GetAklessTmpIdentityForPartnerRequest) GetRoleCode() *string {
	return s.RoleCode
}

func (s *GetAklessTmpIdentityForPartnerRequest) SetAppCode(v string) *GetAklessTmpIdentityForPartnerRequest {
	s.AppCode = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerRequest) SetRoleCode(v string) *GetAklessTmpIdentityForPartnerRequest {
	s.RoleCode = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerRequest) Validate() error {
	return dara.Validate(s)
}
