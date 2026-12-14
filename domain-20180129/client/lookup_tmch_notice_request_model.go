// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLookupTmchNoticeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClaimKey(v string) *LookupTmchNoticeRequest
	GetClaimKey() *string
	SetLang(v string) *LookupTmchNoticeRequest
	GetLang() *string
	SetUserClientIp(v string) *LookupTmchNoticeRequest
	GetUserClientIp() *string
}

type LookupTmchNoticeRequest struct {
	// The claim key of the domain name. You can obtain the claim key by calling the [CheckDomainSunriseClaim](https://help.aliyun.com/document_detail/97210.htm?spm=a2c4g.11186623.0.0.4aec615fTVPYjt) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2017092100/8/2/1/kDfu9htHGEx_y-LJ3XSlKMZ70000020001
	ClaimKey *string `json:"ClaimKey,omitempty" xml:"ClaimKey,omitempty"`
	// The language of the error message returned by the API operation. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// Default value: **en**.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The IP address of the client. You can set this parameter to **127.0.0.1**.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
}

func (s LookupTmchNoticeRequest) String() string {
	return dara.Prettify(s)
}

func (s LookupTmchNoticeRequest) GoString() string {
	return s.String()
}

func (s *LookupTmchNoticeRequest) GetClaimKey() *string {
	return s.ClaimKey
}

func (s *LookupTmchNoticeRequest) GetLang() *string {
	return s.Lang
}

func (s *LookupTmchNoticeRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *LookupTmchNoticeRequest) SetClaimKey(v string) *LookupTmchNoticeRequest {
	s.ClaimKey = &v
	return s
}

func (s *LookupTmchNoticeRequest) SetLang(v string) *LookupTmchNoticeRequest {
	s.Lang = &v
	return s
}

func (s *LookupTmchNoticeRequest) SetUserClientIp(v string) *LookupTmchNoticeRequest {
	s.UserClientIp = &v
	return s
}

func (s *LookupTmchNoticeRequest) Validate() error {
	return dara.Validate(s)
}
