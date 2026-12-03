// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSceneDefensePoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceGroupId(v string) *DescribeSceneDefensePoliciesRequest
	GetResourceGroupId() *string
	SetStatus(v string) *DescribeSceneDefensePoliciesRequest
	GetStatus() *string
	SetTemplate(v string) *DescribeSceneDefensePoliciesRequest
	GetTemplate() *string
}

type DescribeSceneDefensePoliciesRequest struct {
	// The ID of the resource group to which the Anti-DDoS Pro or Anti-DDoS Premium instance belongs in Resource Management.
	//
	// If you do not specify this parameter, the default resource group is used.
	//
	// example:
	//
	// rg-acfm2pz25js****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The effective status of the policy that you want to query. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Pending to take effect.
	//
	// - **2**: In effect.
	//
	// - **3**: Expired.
	//
	// example:
	//
	// 1
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The template type used by the policy that you want to query. Valid values:
	//
	// - **promotion**: Important Activity template.
	//
	// - **bypass**: Full forwarding template.
	//
	// example:
	//
	// promotion
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
}

func (s DescribeSceneDefensePoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSceneDefensePoliciesRequest) GoString() string {
	return s.String()
}

func (s *DescribeSceneDefensePoliciesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeSceneDefensePoliciesRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeSceneDefensePoliciesRequest) GetTemplate() *string {
	return s.Template
}

func (s *DescribeSceneDefensePoliciesRequest) SetResourceGroupId(v string) *DescribeSceneDefensePoliciesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeSceneDefensePoliciesRequest) SetStatus(v string) *DescribeSceneDefensePoliciesRequest {
	s.Status = &v
	return s
}

func (s *DescribeSceneDefensePoliciesRequest) SetTemplate(v string) *DescribeSceneDefensePoliciesRequest {
	s.Template = &v
	return s
}

func (s *DescribeSceneDefensePoliciesRequest) Validate() error {
	return dara.Validate(s)
}
