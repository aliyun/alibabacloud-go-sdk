// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEgressProxyGatewaysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEgressProxyConfigurationIds(v []*string) *ListEgressProxyGatewaysRequest
	GetEgressProxyConfigurationIds() []*string
	SetEgressProxyGatewayIds(v []*string) *ListEgressProxyGatewaysRequest
	GetEgressProxyGatewayIds() []*string
	SetEgressProxyGatewayNames(v []*string) *ListEgressProxyGatewaysRequest
	GetEgressProxyGatewayNames() []*string
	SetMaxResults(v int32) *ListEgressProxyGatewaysRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListEgressProxyGatewaysRequest
	GetNextToken() *string
	SetResourceGroupId(v string) *ListEgressProxyGatewaysRequest
	GetResourceGroupId() *string
	SetSkip(v int32) *ListEgressProxyGatewaysRequest
	GetSkip() *int32
	SetStatus(v string) *ListEgressProxyGatewaysRequest
	GetStatus() *string
	SetTag(v []*ListEgressProxyGatewaysRequestTag) *ListEgressProxyGatewaysRequest
	GetTag() []*ListEgressProxyGatewaysRequestTag
	SetVpcIds(v []*string) *ListEgressProxyGatewaysRequest
	GetVpcIds() []*string
}

type ListEgressProxyGatewaysRequest struct {
	// The IDs of the egress proxy configurations.
	EgressProxyConfigurationIds []*string `json:"EgressProxyConfigurationIds,omitempty" xml:"EgressProxyConfigurationIds,omitempty" type:"Repeated"`
	// The IDs of the egress proxy gateway instances.
	EgressProxyGatewayIds []*string `json:"EgressProxyGatewayIds,omitempty" xml:"EgressProxyGatewayIds,omitempty" type:"Repeated"`
	// The names of the egress proxy gateway instances.
	EgressProxyGatewayNames []*string `json:"EgressProxyGatewayNames,omitempty" xml:"EgressProxyGatewayNames,omitempty" type:"Repeated"`
	// The maximum number of entries to return per page during paging for a paged query. Valid values: 1 to 1000. Default value: 20.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to retrieve the next page of results. Valid values:
	//
	// - Leave this parameter empty for the first query or when no subsequent query is required.
	//
	// - If a subsequent query is required, set this parameter to the NextToken value returned from the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I4FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfm4jcyx5e****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The number of entries to skip during paging for a paged query. The value must be greater than or equal to 0. Default value: 0.
	//
	// example:
	//
	// 0
	Skip *int32 `json:"Skip,omitempty" xml:"Skip,omitempty"`
	// Filters the results by the instance status. Valid values:
	//
	// - **Provisioning**: The instance is being created.
	//
	// - **Active**: The instance is running.
	//
	// - **Configuring**: The instance is being reconfigured.
	//
	// - **Inactive**: The instance is stopped.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of tags used to filter the results.
	Tag []*ListEgressProxyGatewaysRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The IDs of the virtual private clouds (VPCs) to which the instances belong.
	VpcIds []*string `json:"VpcIds,omitempty" xml:"VpcIds,omitempty" type:"Repeated"`
}

func (s ListEgressProxyGatewaysRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyGatewaysRequest) GoString() string {
	return s.String()
}

func (s *ListEgressProxyGatewaysRequest) GetEgressProxyConfigurationIds() []*string {
	return s.EgressProxyConfigurationIds
}

func (s *ListEgressProxyGatewaysRequest) GetEgressProxyGatewayIds() []*string {
	return s.EgressProxyGatewayIds
}

func (s *ListEgressProxyGatewaysRequest) GetEgressProxyGatewayNames() []*string {
	return s.EgressProxyGatewayNames
}

func (s *ListEgressProxyGatewaysRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEgressProxyGatewaysRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEgressProxyGatewaysRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListEgressProxyGatewaysRequest) GetSkip() *int32 {
	return s.Skip
}

func (s *ListEgressProxyGatewaysRequest) GetStatus() *string {
	return s.Status
}

func (s *ListEgressProxyGatewaysRequest) GetTag() []*ListEgressProxyGatewaysRequestTag {
	return s.Tag
}

func (s *ListEgressProxyGatewaysRequest) GetVpcIds() []*string {
	return s.VpcIds
}

func (s *ListEgressProxyGatewaysRequest) SetEgressProxyConfigurationIds(v []*string) *ListEgressProxyGatewaysRequest {
	s.EgressProxyConfigurationIds = v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetEgressProxyGatewayIds(v []*string) *ListEgressProxyGatewaysRequest {
	s.EgressProxyGatewayIds = v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetEgressProxyGatewayNames(v []*string) *ListEgressProxyGatewaysRequest {
	s.EgressProxyGatewayNames = v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetMaxResults(v int32) *ListEgressProxyGatewaysRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetNextToken(v string) *ListEgressProxyGatewaysRequest {
	s.NextToken = &v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetResourceGroupId(v string) *ListEgressProxyGatewaysRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetSkip(v int32) *ListEgressProxyGatewaysRequest {
	s.Skip = &v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetStatus(v string) *ListEgressProxyGatewaysRequest {
	s.Status = &v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetTag(v []*ListEgressProxyGatewaysRequestTag) *ListEgressProxyGatewaysRequest {
	s.Tag = v
	return s
}

func (s *ListEgressProxyGatewaysRequest) SetVpcIds(v []*string) *ListEgressProxyGatewaysRequest {
	s.VpcIds = v
	return s
}

func (s *ListEgressProxyGatewaysRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEgressProxyGatewaysRequestTag struct {
	// The tag key. The key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 256 characters in length and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListEgressProxyGatewaysRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyGatewaysRequestTag) GoString() string {
	return s.String()
}

func (s *ListEgressProxyGatewaysRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListEgressProxyGatewaysRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListEgressProxyGatewaysRequestTag) SetKey(v string) *ListEgressProxyGatewaysRequestTag {
	s.Key = &v
	return s
}

func (s *ListEgressProxyGatewaysRequestTag) SetValue(v string) *ListEgressProxyGatewaysRequestTag {
	s.Value = &v
	return s
}

func (s *ListEgressProxyGatewaysRequestTag) Validate() error {
	return dara.Validate(s)
}
