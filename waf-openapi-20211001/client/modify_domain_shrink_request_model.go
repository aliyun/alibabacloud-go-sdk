// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDomainShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessType(v string) *ModifyDomainShrinkRequest
	GetAccessType() *string
	SetDomain(v string) *ModifyDomainShrinkRequest
	GetDomain() *string
	SetDomainId(v string) *ModifyDomainShrinkRequest
	GetDomainId() *string
	SetDryRun(v bool) *ModifyDomainShrinkRequest
	GetDryRun() *bool
	SetInstanceId(v string) *ModifyDomainShrinkRequest
	GetInstanceId() *string
	SetListenShrink(v string) *ModifyDomainShrinkRequest
	GetListenShrink() *string
	SetRedirectShrink(v string) *ModifyDomainShrinkRequest
	GetRedirectShrink() *string
	SetRegionId(v string) *ModifyDomainShrinkRequest
	GetRegionId() *string
}

type ModifyDomainShrinkRequest struct {
	// The access mode of the WAF instance. Valid values:
	//
	// - **share**: CNAME access. This is the default value.
	//
	// - **hybrid_cloud_cname**: Hybrid Cloud CNAME access.
	//
	// example:
	//
	// share
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The domain name.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the domain name.
	//
	// example:
	//
	// www.aliyundoc.com-waf
	DomainId *string `json:"DomainId,omitempty" xml:"DomainId,omitempty"`
	// Specifies whether to enable dry run mode. If this parameter is not specified, a regular request is sent. Valid values:
	//
	// - **true**: A dry run request is sent. The system only checks whether the request meets the execution conditions and does not perform the specified operation. If the dry run fails, the corresponding error code is returned. If the dry run succeeds, the error code Waf.Pullin.DryRunOperation is returned.
	//
	// - **false**: A regular request is sent. The specified operation is performed if the check succeeds.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the WAF instance.
	//
	// > You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// waf_cdnsdf3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The listener configurations.
	//
	// This parameter is required.
	ListenShrink *string `json:"Listen,omitempty" xml:"Listen,omitempty"`
	// The forwarding configurations.
	//
	// This parameter is required.
	RedirectShrink *string `json:"Redirect,omitempty" xml:"Redirect,omitempty"`
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyDomainShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDomainShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyDomainShrinkRequest) GetAccessType() *string {
	return s.AccessType
}

func (s *ModifyDomainShrinkRequest) GetDomain() *string {
	return s.Domain
}

func (s *ModifyDomainShrinkRequest) GetDomainId() *string {
	return s.DomainId
}

func (s *ModifyDomainShrinkRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDomainShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDomainShrinkRequest) GetListenShrink() *string {
	return s.ListenShrink
}

func (s *ModifyDomainShrinkRequest) GetRedirectShrink() *string {
	return s.RedirectShrink
}

func (s *ModifyDomainShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDomainShrinkRequest) SetAccessType(v string) *ModifyDomainShrinkRequest {
	s.AccessType = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetDomain(v string) *ModifyDomainShrinkRequest {
	s.Domain = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetDomainId(v string) *ModifyDomainShrinkRequest {
	s.DomainId = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetDryRun(v bool) *ModifyDomainShrinkRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetInstanceId(v string) *ModifyDomainShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetListenShrink(v string) *ModifyDomainShrinkRequest {
	s.ListenShrink = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetRedirectShrink(v string) *ModifyDomainShrinkRequest {
	s.RedirectShrink = &v
	return s
}

func (s *ModifyDomainShrinkRequest) SetRegionId(v string) *ModifyDomainShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDomainShrinkRequest) Validate() error {
	return dara.Validate(s)
}
