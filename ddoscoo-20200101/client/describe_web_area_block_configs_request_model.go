// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebAreaBlockConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomains(v []*string) *DescribeWebAreaBlockConfigsRequest
	GetDomains() []*string
	SetResourceGroupId(v string) *DescribeWebAreaBlockConfigsRequest
	GetResourceGroupId() *string
}

type DescribeWebAreaBlockConfigsRequest struct {
	// The domain names of the website services.
	//
	// > The domain names must have forwarding rules for website services configured. You can call the [DescribeDomains](https://help.aliyun.com/document_detail/91724.html) operation to query all domain names.
	//
	// This parameter is required.
	Domains []*string `json:"Domains,omitempty" xml:"Domains,omitempty" type:"Repeated"`
	// The ID of the resource group to which the Anti-DDoS Pro or Anti-DDoS Premium instance belongs in Resource Management. By default, this parameter is empty, which indicates the default resource group.
	//
	// example:
	//
	// default
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeWebAreaBlockConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebAreaBlockConfigsRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebAreaBlockConfigsRequest) GetDomains() []*string {
	return s.Domains
}

func (s *DescribeWebAreaBlockConfigsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeWebAreaBlockConfigsRequest) SetDomains(v []*string) *DescribeWebAreaBlockConfigsRequest {
	s.Domains = v
	return s
}

func (s *DescribeWebAreaBlockConfigsRequest) SetResourceGroupId(v string) *DescribeWebAreaBlockConfigsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeWebAreaBlockConfigsRequest) Validate() error {
	return dara.Validate(s)
}
