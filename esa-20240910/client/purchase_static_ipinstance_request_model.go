// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPurchaseStaticIPInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSiteInstanceId(v string) *PurchaseStaticIPInstanceRequest
	GetSiteInstanceId() *string
}

type PurchaseStaticIPInstanceRequest struct {
	// The site instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// esa-site-23kde*****
	SiteInstanceId *string `json:"SiteInstanceId,omitempty" xml:"SiteInstanceId,omitempty"`
}

func (s PurchaseStaticIPInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s PurchaseStaticIPInstanceRequest) GoString() string {
	return s.String()
}

func (s *PurchaseStaticIPInstanceRequest) GetSiteInstanceId() *string {
	return s.SiteInstanceId
}

func (s *PurchaseStaticIPInstanceRequest) SetSiteInstanceId(v string) *PurchaseStaticIPInstanceRequest {
	s.SiteInstanceId = &v
	return s
}

func (s *PurchaseStaticIPInstanceRequest) Validate() error {
	return dara.Validate(s)
}
