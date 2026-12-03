// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSitePairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DeleteSitePairRequest
	GetSecurityToken() *string
	SetSitePairId(v string) *DeleteSitePairRequest
	GetSitePairId() *string
}

type DeleteSitePairRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0003obqyc8f8a6u3bfw4
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DeleteSitePairRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSitePairRequest) GoString() string {
	return s.String()
}

func (s *DeleteSitePairRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteSitePairRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DeleteSitePairRequest) SetSecurityToken(v string) *DeleteSitePairRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteSitePairRequest) SetSitePairId(v string) *DeleteSitePairRequest {
	s.SitePairId = &v
	return s
}

func (s *DeleteSitePairRequest) Validate() error {
	return dara.Validate(s)
}
