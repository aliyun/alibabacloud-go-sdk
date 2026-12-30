// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEgressProxyGatewaysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEgressProxyGateways(v []*ListEgressProxyGatewaysResponseBodyEgressProxyGateways) *ListEgressProxyGatewaysResponseBody
	GetEgressProxyGateways() []*ListEgressProxyGatewaysResponseBodyEgressProxyGateways
	SetMaxResults(v int32) *ListEgressProxyGatewaysResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEgressProxyGatewaysResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEgressProxyGatewaysResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListEgressProxyGatewaysResponseBody
	GetTotalCount() *int32
}

type ListEgressProxyGatewaysResponseBody struct {
	// The list of egress proxy gateway instances.
	EgressProxyGateways []*ListEgressProxyGatewaysResponseBodyEgressProxyGateways `json:"EgressProxyGateways,omitempty" xml:"EgressProxyGateways,omitempty" type:"Repeated"`
	// The maximum number of entries returned for this request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to retrieve the next page of results. Valid values:
	//
	// - If NextToken is empty, no subsequent query is required.
	//
	// - If NextToken is returned, the value indicates the token used to start the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I4FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A05AB6-3B8A-561C-8CC6-D061498BDEBC
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of egress proxy gateway instances that meet the query conditions.
	//
	// example:
	//
	// 4
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListEgressProxyGatewaysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyGatewaysResponseBody) GoString() string {
	return s.String()
}

func (s *ListEgressProxyGatewaysResponseBody) GetEgressProxyGateways() []*ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	return s.EgressProxyGateways
}

func (s *ListEgressProxyGatewaysResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEgressProxyGatewaysResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEgressProxyGatewaysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEgressProxyGatewaysResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListEgressProxyGatewaysResponseBody) SetEgressProxyGateways(v []*ListEgressProxyGatewaysResponseBodyEgressProxyGateways) *ListEgressProxyGatewaysResponseBody {
	s.EgressProxyGateways = v
	return s
}

func (s *ListEgressProxyGatewaysResponseBody) SetMaxResults(v int32) *ListEgressProxyGatewaysResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBody) SetNextToken(v string) *ListEgressProxyGatewaysResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBody) SetRequestId(v string) *ListEgressProxyGatewaysResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBody) SetTotalCount(v int32) *ListEgressProxyGatewaysResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBody) Validate() error {
	if s.EgressProxyGateways != nil {
		for _, item := range s.EgressProxyGateways {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEgressProxyGatewaysResponseBodyEgressProxyGateways struct {
	// The time when the egress proxy gateway instance was created. The time is displayed in UTC in the `YYYY-MM-DDThh:mm:ssZ` format.
	//
	// example:
	//
	// 2022-07-02T02:49:05Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The ID of the default egress IP pool for the egress proxy gateway instance. Traffic that does not match any egress rules uses the default egress IP pool.
	//
	// example:
	//
	// eppool-gw80d96a96ca0b00****
	DefaultEgressProxyIpPoolId *string `json:"DefaultEgressProxyIpPoolId,omitempty" xml:"DefaultEgressProxyIpPoolId,omitempty"`
	// The description of the egress proxy gateway instance. The description must be 2 to 256 characters in length and can contain Chinese characters, letters, digits, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress proxy configuration associated with the egress proxy gateway instance.
	//
	// example:
	//
	// epc-uf609a6a8fdf9f4****
	EgressProxyConfigurationId *string `json:"EgressProxyConfigurationId,omitempty" xml:"EgressProxyConfigurationId,omitempty"`
	// The ID of the egress proxy gateway instance.
	//
	// example:
	//
	// epg-gw80bb6a94f835db****
	EgressProxyGatewayId *string `json:"EgressProxyGatewayId,omitempty" xml:"EgressProxyGatewayId,omitempty"`
	// The name of the egress proxy gateway instance. The name must be 2 to 128 characters in length and must start with a letter or a Chinese character. It can contain Chinese characters, letters, digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyGatewayName *string `json:"EgressProxyGatewayName,omitempty" xml:"EgressProxyGatewayName,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmypqurk****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The status of the egress proxy gateway instance. Valid values:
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
	// The list of tags.
	Tags []*ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The ID of the VPC to which the egress proxy gateway instance belongs.
	//
	// example:
	//
	// vpc-m5e03az9xwn6siqft****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListEgressProxyGatewaysResponseBodyEgressProxyGateways) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GoString() string {
	return s.String()
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetDefaultEgressProxyIpPoolId() *string {
	return s.DefaultEgressProxyIpPoolId
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetDescription() *string {
	return s.Description
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetEgressProxyConfigurationId() *string {
	return s.EgressProxyConfigurationId
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetEgressProxyGatewayId() *string {
	return s.EgressProxyGatewayId
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetEgressProxyGatewayName() *string {
	return s.EgressProxyGatewayName
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetStatus() *string {
	return s.Status
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetTags() []*ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags {
	return s.Tags
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) GetVpcId() *string {
	return s.VpcId
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetCreateTime(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.CreateTime = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetDefaultEgressProxyIpPoolId(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.DefaultEgressProxyIpPoolId = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetDescription(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.Description = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetEgressProxyConfigurationId(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.EgressProxyConfigurationId = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetEgressProxyGatewayId(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.EgressProxyGatewayId = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetEgressProxyGatewayName(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.EgressProxyGatewayName = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetResourceGroupId(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.ResourceGroupId = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetStatus(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.Status = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetTags(v []*ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.Tags = v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) SetVpcId(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGateways {
	s.VpcId = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGateways) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags struct {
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

func (s ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) GoString() string {
	return s.String()
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) GetKey() *string {
	return s.Key
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) GetValue() *string {
	return s.Value
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) SetKey(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags {
	s.Key = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) SetValue(v string) *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags {
	s.Value = &v
	return s
}

func (s *ListEgressProxyGatewaysResponseBodyEgressProxyGatewaysTags) Validate() error {
	return dara.Validate(s)
}
