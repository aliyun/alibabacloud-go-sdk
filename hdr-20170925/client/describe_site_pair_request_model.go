// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeSitePairRequest
	GetSecurityToken() *string
	SetSitePairId(v string) *DescribeSitePairRequest
	GetSitePairId() *string
}

type DescribeSitePairRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The site pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007rvzart0c4cn130df
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DescribeSitePairRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairRequest) GoString() string {
	return s.String()
}

func (s *DescribeSitePairRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeSitePairRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSitePairRequest) SetSecurityToken(v string) *DescribeSitePairRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeSitePairRequest) SetSitePairId(v string) *DescribeSitePairRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeSitePairRequest) Validate() error {
	return dara.Validate(s)
}
