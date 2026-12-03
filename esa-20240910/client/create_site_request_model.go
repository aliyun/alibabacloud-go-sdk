// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSiteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessType(v string) *CreateSiteRequest
	GetAccessType() *string
	SetCoverage(v string) *CreateSiteRequest
	GetCoverage() *string
	SetInstanceId(v string) *CreateSiteRequest
	GetInstanceId() *string
	SetResourceGroupId(v string) *CreateSiteRequest
	GetResourceGroupId() *string
	SetResourceOwner(v int64) *CreateSiteRequest
	GetResourceOwner() *int64
	SetSiteName(v string) *CreateSiteRequest
	GetSiteName() *string
}

type CreateSiteRequest struct {
	// The access type of the site. Valid values:
	//
	// - **NS**: Access by using managed name servers.
	//
	// - **CNAME**: Access by configuring a CNAME record.
	//
	// This parameter is required.
	//
	// example:
	//
	// NS
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The acceleration region. Valid values:
	//
	// - **domestic**: The Chinese mainland.
	//
	// - **global**: Global.
	//
	// - **overseas**: Global (excluding the Chinese mainland).
	//
	// This parameter is required.
	//
	// example:
	//
	// domestic
	Coverage *string `json:"Coverage,omitempty" xml:"Coverage,omitempty"`
	// The instance ID. You can obtain the instance ID by calling the [ListUserRatePlanInstances](https://help.aliyun.com/document_detail/2852398.html) operation. Specify at least one of the instance ID and the site ID. If both are specified, the instance ID takes precedence.
	//
	// This parameter is required.
	//
	// example:
	//
	// dbaudit-cn-nwy349jdb03
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The resource group ID. If you do not specify this parameter, the system automatically uses the default resource group ID.
	//
	// example:
	//
	// rg-acfmw4znnok****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The UID of the owner of the site plan associated with the site. By default, you do not need to specify this parameter. Specify this parameter only when you use a cross-account shared site plan.
	//
	// example:
	//
	// 122********801267
	ResourceOwner *int64 `json:"ResourceOwner,omitempty" xml:"ResourceOwner,omitempty"`
	// The site name.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.com
	SiteName *string `json:"SiteName,omitempty" xml:"SiteName,omitempty"`
}

func (s CreateSiteRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteRequest) GoString() string {
	return s.String()
}

func (s *CreateSiteRequest) GetAccessType() *string {
	return s.AccessType
}

func (s *CreateSiteRequest) GetCoverage() *string {
	return s.Coverage
}

func (s *CreateSiteRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateSiteRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateSiteRequest) GetResourceOwner() *int64 {
	return s.ResourceOwner
}

func (s *CreateSiteRequest) GetSiteName() *string {
	return s.SiteName
}

func (s *CreateSiteRequest) SetAccessType(v string) *CreateSiteRequest {
	s.AccessType = &v
	return s
}

func (s *CreateSiteRequest) SetCoverage(v string) *CreateSiteRequest {
	s.Coverage = &v
	return s
}

func (s *CreateSiteRequest) SetInstanceId(v string) *CreateSiteRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateSiteRequest) SetResourceGroupId(v string) *CreateSiteRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateSiteRequest) SetResourceOwner(v int64) *CreateSiteRequest {
	s.ResourceOwner = &v
	return s
}

func (s *CreateSiteRequest) SetSiteName(v string) *CreateSiteRequest {
	s.SiteName = &v
	return s
}

func (s *CreateSiteRequest) Validate() error {
	return dara.Validate(s)
}
