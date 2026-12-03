// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebPreciseAccessRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomains(v []*string) *DescribeWebPreciseAccessRuleRequest
	GetDomains() []*string
	SetOwner(v string) *DescribeWebPreciseAccessRuleRequest
	GetOwner() *string
	SetResourceGroupId(v string) *DescribeWebPreciseAccessRuleRequest
	GetResourceGroupId() *string
}

type DescribeWebPreciseAccessRuleRequest struct {
	// The domain names of the website services.
	//
	// > The domain names must be configured with forwarding rules for website services. You can call [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) to query all domain names.
	//
	// This parameter is required.
	Domains []*string `json:"Domains,omitempty" xml:"Domains,omitempty" type:"Repeated"`
	// The source of the rules. Valid values:
	//
	// - **manual**: manually added (default)
	//
	// - **clover**: automatically generated
	//
	// example:
	//
	// manual
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The ID of the resource group to which the Anti-DDoS Pro or Anti-DDoS Premium instance belongs in Resource Management. If this parameter is left empty, the instance belongs to the default resource group.
	//
	// example:
	//
	// default
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeWebPreciseAccessRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebPreciseAccessRuleRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebPreciseAccessRuleRequest) GetDomains() []*string {
	return s.Domains
}

func (s *DescribeWebPreciseAccessRuleRequest) GetOwner() *string {
	return s.Owner
}

func (s *DescribeWebPreciseAccessRuleRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeWebPreciseAccessRuleRequest) SetDomains(v []*string) *DescribeWebPreciseAccessRuleRequest {
	s.Domains = v
	return s
}

func (s *DescribeWebPreciseAccessRuleRequest) SetOwner(v string) *DescribeWebPreciseAccessRuleRequest {
	s.Owner = &v
	return s
}

func (s *DescribeWebPreciseAccessRuleRequest) SetResourceGroupId(v string) *DescribeWebPreciseAccessRuleRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeWebPreciseAccessRuleRequest) Validate() error {
	return dara.Validate(s)
}
