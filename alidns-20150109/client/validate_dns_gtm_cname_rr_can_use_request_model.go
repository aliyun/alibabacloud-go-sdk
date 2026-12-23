// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateDnsGtmCnameRrCanUseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCnameMode(v string) *ValidateDnsGtmCnameRrCanUseRequest
	GetCnameMode() *string
	SetCnameRr(v string) *ValidateDnsGtmCnameRrCanUseRequest
	GetCnameRr() *string
	SetCnameType(v string) *ValidateDnsGtmCnameRrCanUseRequest
	GetCnameType() *string
	SetCnameZone(v string) *ValidateDnsGtmCnameRrCanUseRequest
	GetCnameZone() *string
	SetInstanceId(v string) *ValidateDnsGtmCnameRrCanUseRequest
	GetInstanceId() *string
	SetLang(v string) *ValidateDnsGtmCnameRrCanUseRequest
	GetLang() *string
}

type ValidateDnsGtmCnameRrCanUseRequest struct {
	// The CNAME access mode. Valid values: CUSTOM (custom), SYSTEM_ASSIGN (system-assigned).
	//
	// This parameter is required.
	//
	// example:
	//
	// CUSTOM
	CnameMode *string `json:"CnameMode,omitempty" xml:"CnameMode,omitempty"`
	// The custom CNAME host record to be checked.
	//
	// This parameter is required.
	//
	// example:
	//
	// www
	CnameRr *string `json:"CnameRr,omitempty" xml:"CnameRr,omitempty"`
	// The CNAME access type. Valid values: PUBLIC (Internet-facing).
	//
	// This parameter is required.
	//
	// example:
	//
	// PUBLIC
	CnameType *string `json:"CnameType,omitempty" xml:"CnameType,omitempty"`
	// The primary domain name used for CNAME access.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.com
	CnameZone *string `json:"CnameZone,omitempty" xml:"CnameZone,omitempty"`
	// The ID of the GTM instance whose hostname is to be checked.
	//
	// This parameter is required.
	//
	// example:
	//
	// gtm-cn-wwo3a3hbz**
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The language of the response. Valid values: zh for Chinese, en for English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s ValidateDnsGtmCnameRrCanUseRequest) String() string {
	return dara.Prettify(s)
}

func (s ValidateDnsGtmCnameRrCanUseRequest) GoString() string {
	return s.String()
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) GetCnameMode() *string {
	return s.CnameMode
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) GetCnameRr() *string {
	return s.CnameRr
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) GetCnameType() *string {
	return s.CnameType
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) GetCnameZone() *string {
	return s.CnameZone
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) GetLang() *string {
	return s.Lang
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) SetCnameMode(v string) *ValidateDnsGtmCnameRrCanUseRequest {
	s.CnameMode = &v
	return s
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) SetCnameRr(v string) *ValidateDnsGtmCnameRrCanUseRequest {
	s.CnameRr = &v
	return s
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) SetCnameType(v string) *ValidateDnsGtmCnameRrCanUseRequest {
	s.CnameType = &v
	return s
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) SetCnameZone(v string) *ValidateDnsGtmCnameRrCanUseRequest {
	s.CnameZone = &v
	return s
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) SetInstanceId(v string) *ValidateDnsGtmCnameRrCanUseRequest {
	s.InstanceId = &v
	return s
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) SetLang(v string) *ValidateDnsGtmCnameRrCanUseRequest {
	s.Lang = &v
	return s
}

func (s *ValidateDnsGtmCnameRrCanUseRequest) Validate() error {
	return dara.Validate(s)
}
