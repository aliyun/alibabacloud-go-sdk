// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSiteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSiteId(v string) *DescribeSiteRequest
	GetSiteId() *string
}

type DescribeSiteRequest struct {
	// The site ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// si-000bzkmmlwh01trrecuw
	SiteId *string `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
}

func (s DescribeSiteRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteRequest) GoString() string {
	return s.String()
}

func (s *DescribeSiteRequest) GetSiteId() *string {
	return s.SiteId
}

func (s *DescribeSiteRequest) SetSiteId(v string) *DescribeSiteRequest {
	s.SiteId = &v
	return s
}

func (s *DescribeSiteRequest) Validate() error {
	return dara.Validate(s)
}
