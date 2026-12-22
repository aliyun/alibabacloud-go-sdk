// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainBasicConfigsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomainConfigs(v []*DescribeDomainBasicConfigsResponseBodyDomainConfigs) *DescribeDomainBasicConfigsResponseBody
	GetDomainConfigs() []*DescribeDomainBasicConfigsResponseBodyDomainConfigs
	SetRequestId(v string) *DescribeDomainBasicConfigsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeDomainBasicConfigsResponseBody
	GetTotalCount() *int32
}

type DescribeDomainBasicConfigsResponseBody struct {
	// The list of domain configuration details.
	DomainConfigs []*DescribeDomainBasicConfigsResponseBodyDomainConfigs `json:"DomainConfigs,omitempty" xml:"DomainConfigs,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of queried domain configurations.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeDomainBasicConfigsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainBasicConfigsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainBasicConfigsResponseBody) GetDomainConfigs() []*DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	return s.DomainConfigs
}

func (s *DescribeDomainBasicConfigsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainBasicConfigsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeDomainBasicConfigsResponseBody) SetDomainConfigs(v []*DescribeDomainBasicConfigsResponseBodyDomainConfigs) *DescribeDomainBasicConfigsResponseBody {
	s.DomainConfigs = v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBody) SetRequestId(v string) *DescribeDomainBasicConfigsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBody) SetTotalCount(v int32) *DescribeDomainBasicConfigsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBody) Validate() error {
	if s.DomainConfigs != nil {
		for _, item := range s.DomainConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDomainBasicConfigsResponseBodyDomainConfigs struct {
	// The access mode of the domain name. Valid values:
	//
	// - **waf-cloud-dns**: CNAME access.
	//
	// - **waf-cloud-native**: transparent access.
	//
	// example:
	//
	// waf-cloud-dns
	AccessType *string `json:"AccessType,omitempty" xml:"AccessType,omitempty"`
	// The status of the custom mitigation policy feature. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	AclStatus *int32 `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The mode of the HTTP flood protection feature. Valid values:
	//
	// - **0**: **Protection*	- mode.
	//
	// - **1**: **Protection-Emergency*	- mode.
	//
	// example:
	//
	// 0
	CcMode *int32 `json:"CcMode,omitempty" xml:"CcMode,omitempty"`
	// The status of the HTTP flood protection feature. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	CcStatus *int32 `json:"CcStatus,omitempty" xml:"CcStatus,omitempty"`
	// The domain name.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The source of the domain configuration. The value is fixed as **WAF**, which indicates that the domain is added through the Web Application Firewall (WAF) service.
	//
	// example:
	//
	// WAF
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The status of the domain configuration. Valid values:
	//
	// - **0**: invalid (deleted).
	//
	// - **1**: valid (created).
	//
	// - **10**: creating.
	//
	// - **11**: creation failed.
	//
	// - **20**: deleting.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The version number of the current configuration.
	//
	// example:
	//
	// 0
	Version *int64 `json:"Version,omitempty" xml:"Version,omitempty"`
	// The mode of the rule protection engine feature. Valid values:
	//
	// - **0**: **Block*	- mode.
	//
	// - **1**: **Alert*	- mode.
	//
	// example:
	//
	// 0
	WafMode *int32 `json:"WafMode,omitempty" xml:"WafMode,omitempty"`
	// The status of the rule protection engine feature. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	WafStatus *int32 `json:"WafStatus,omitempty" xml:"WafStatus,omitempty"`
}

func (s DescribeDomainBasicConfigsResponseBodyDomainConfigs) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainBasicConfigsResponseBodyDomainConfigs) GoString() string {
	return s.String()
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetAccessType() *string {
	return s.AccessType
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetAclStatus() *int32 {
	return s.AclStatus
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetCcMode() *int32 {
	return s.CcMode
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetCcStatus() *int32 {
	return s.CcStatus
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetDomain() *string {
	return s.Domain
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetOwner() *string {
	return s.Owner
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetVersion() *int64 {
	return s.Version
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetWafMode() *int32 {
	return s.WafMode
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) GetWafStatus() *int32 {
	return s.WafStatus
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetAccessType(v string) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.AccessType = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetAclStatus(v int32) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.AclStatus = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetCcMode(v int32) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.CcMode = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetCcStatus(v int32) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.CcStatus = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetDomain(v string) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.Domain = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetOwner(v string) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.Owner = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetStatus(v int32) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.Status = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetVersion(v int64) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.Version = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetWafMode(v int32) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.WafMode = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) SetWafStatus(v int32) *DescribeDomainBasicConfigsResponseBodyDomainConfigs {
	s.WafStatus = &v
	return s
}

func (s *DescribeDomainBasicConfigsResponseBodyDomainConfigs) Validate() error {
	return dara.Validate(s)
}
