// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeSitePairStatisticsRequest
	GetSecurityToken() *string
	SetSitePairId(v string) *DescribeSitePairStatisticsRequest
	GetSitePairId() *string
}

type DescribeSitePairStatisticsRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// ID of the site pair.
	//
	// example:
	//
	// s-0005qxusucbp8acutbrv
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DescribeSitePairStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSitePairStatisticsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeSitePairStatisticsRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSitePairStatisticsRequest) SetSecurityToken(v string) *DescribeSitePairStatisticsRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeSitePairStatisticsRequest) SetSitePairId(v string) *DescribeSitePairStatisticsRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeSitePairStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
