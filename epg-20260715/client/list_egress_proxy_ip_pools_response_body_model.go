// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEgressProxyIpPoolsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEgressProxyIpPools(v []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) *ListEgressProxyIpPoolsResponseBody
	GetEgressProxyIpPools() []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools
	SetMaxResults(v int32) *ListEgressProxyIpPoolsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEgressProxyIpPoolsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEgressProxyIpPoolsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListEgressProxyIpPoolsResponseBody
	GetTotalCount() *int32
}

type ListEgressProxyIpPoolsResponseBody struct {
	// The list of egress proxy IP pools.
	EgressProxyIpPools []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools `json:"EgressProxyIpPools,omitempty" xml:"EgressProxyIpPools,omitempty" type:"Repeated"`
	// The maximum number of entries returned per page in the current query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If NextToken is empty, no next query is required.
	//
	// - If NextToken has a value, the value is the token for the next query.
	//
	// example:
	//
	// caeba0bbb2be03f8****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// C79118A9-CA6D-5359-B53E-111BE8A03DCF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of egress proxy IP pools that meet the conditions.
	//
	// example:
	//
	// 3
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListEgressProxyIpPoolsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyIpPoolsResponseBody) GoString() string {
	return s.String()
}

func (s *ListEgressProxyIpPoolsResponseBody) GetEgressProxyIpPools() []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	return s.EgressProxyIpPools
}

func (s *ListEgressProxyIpPoolsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEgressProxyIpPoolsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEgressProxyIpPoolsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEgressProxyIpPoolsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListEgressProxyIpPoolsResponseBody) SetEgressProxyIpPools(v []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) *ListEgressProxyIpPoolsResponseBody {
	s.EgressProxyIpPools = v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBody) SetMaxResults(v int32) *ListEgressProxyIpPoolsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBody) SetNextToken(v string) *ListEgressProxyIpPoolsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBody) SetRequestId(v string) *ListEgressProxyIpPoolsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBody) SetTotalCount(v int32) *ListEgressProxyIpPoolsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBody) Validate() error {
	if s.EgressProxyIpPools != nil {
		for _, item := range s.EgressProxyIpPools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools struct {
	// The address type of the egress proxy IP pool. Valid values:
	//
	// - **Intranet**: Private network address. Only private network IPv4 addresses (PrivateIpv4Address) in a vSwitch can be added.
	//
	// - **Internet**: Public IP address. Only elastic IP addresses (EipAllocationId) can be added.
	//
	// example:
	//
	// Intranet
	AddressType *string `json:"AddressType,omitempty" xml:"AddressType,omitempty"`
	// The time when the egress proxy IP pool was created. The time is displayed in UTC in the `YYYY-MM-DDThh:mm:ssZ` format.
	//
	// example:
	//
	// 2022-07-02T02:49:05Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the egress proxy IP pool. The description must be 2 to 256 characters in length and can contain letters and Chinese characters. It can also contain digits, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the egress proxy gateway to which the egress proxy IP pool belongs.
	//
	// example:
	//
	// epg-gw80bb6a94f835db****
	EgressProxyGatewayId *string `json:"EgressProxyGatewayId,omitempty" xml:"EgressProxyGatewayId,omitempty"`
	// The ID of the egress proxy IP pool.
	//
	// example:
	//
	// eppool-gw80d96a96ca0b00****
	EgressProxyIpPoolId *string `json:"EgressProxyIpPoolId,omitempty" xml:"EgressProxyIpPoolId,omitempty"`
	// The name of the egress proxy IP pool. The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyIpPoolName *string `json:"EgressProxyIpPoolName,omitempty" xml:"EgressProxyIpPoolName,omitempty"`
	// The hash factor used for consistent hashing scheduling. This parameter is returned only when the Scheduler parameter is set to ConsistentHash. Valid values:
	//
	// - **SourceIP**: Source IP address.
	//
	// - **FiveTuple**: 5-tuple.
	//
	// - **HttpHeader**: HTTP request header.
	//
	// example:
	//
	// SourceIP
	HashFactor *string `json:"HashFactor,omitempty" xml:"HashFactor,omitempty"`
	// The name of the custom hash request header. This parameter is returned only when the HashFactor parameter is set to HttpHeader.
	//
	// example:
	//
	// X-Forwarded-For
	HashHeaderName *string `json:"HashHeaderName,omitempty" xml:"HashHeaderName,omitempty"`
	// The scheduling algorithm for egress IP addresses, which determines how an egress IP address is selected from the IP pool. Valid values:
	//
	// - **Random**: Random scheduling.
	//
	// - **ConsistentHash**: Consistent hashing. If this value is used, the HashFactor parameter is also returned.
	//
	// example:
	//
	// Random
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The status of the egress proxy IP pool. Valid values:
	//
	// - **Provisioning**: The IP pool is being created.
	//
	// - **Available**: The IP pool is available.
	//
	// - **Configuring**: The IP pool is being modified.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of tags.
	Tags []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GoString() string {
	return s.String()
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetAddressType() *string {
	return s.AddressType
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetDescription() *string {
	return s.Description
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetEgressProxyGatewayId() *string {
	return s.EgressProxyGatewayId
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetEgressProxyIpPoolName() *string {
	return s.EgressProxyIpPoolName
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetHashFactor() *string {
	return s.HashFactor
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetHashHeaderName() *string {
	return s.HashHeaderName
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetScheduler() *string {
	return s.Scheduler
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetStatus() *string {
	return s.Status
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) GetTags() []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags {
	return s.Tags
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetAddressType(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.AddressType = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetCreateTime(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.CreateTime = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetDescription(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.Description = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetEgressProxyGatewayId(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.EgressProxyGatewayId = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetEgressProxyIpPoolId(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetEgressProxyIpPoolName(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.EgressProxyIpPoolName = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetHashFactor(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.HashFactor = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetHashHeaderName(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.HashHeaderName = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetScheduler(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.Scheduler = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetStatus(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.Status = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) SetTags(v []*ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools {
	s.Tags = v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPools) Validate() error {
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

type ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags struct {
	// The tag key. The key can be up to 128 characters in length, and cannot start with `aliyun` or `acs:`. It cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 256 characters in length, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) GoString() string {
	return s.String()
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) GetKey() *string {
	return s.Key
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) GetValue() *string {
	return s.Value
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) SetKey(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags {
	s.Key = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) SetValue(v string) *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags {
	s.Value = &v
	return s
}

func (s *ListEgressProxyIpPoolsResponseBodyEgressProxyIpPoolsTags) Validate() error {
	return dara.Validate(s)
}
