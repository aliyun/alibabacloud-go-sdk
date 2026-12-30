// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEgressProxyIpPoolsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEgressProxyGatewayIds(v []*string) *ListEgressProxyIpPoolsRequest
	GetEgressProxyGatewayIds() []*string
	SetEgressProxyIpPoolIds(v []*string) *ListEgressProxyIpPoolsRequest
	GetEgressProxyIpPoolIds() []*string
	SetEgressProxyIpPoolNames(v []*string) *ListEgressProxyIpPoolsRequest
	GetEgressProxyIpPoolNames() []*string
	SetMaxResults(v int32) *ListEgressProxyIpPoolsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListEgressProxyIpPoolsRequest
	GetNextToken() *string
	SetSkip(v int32) *ListEgressProxyIpPoolsRequest
	GetSkip() *int32
	SetStatus(v string) *ListEgressProxyIpPoolsRequest
	GetStatus() *string
	SetTag(v []*ListEgressProxyIpPoolsRequestTag) *ListEgressProxyIpPoolsRequest
	GetTag() []*ListEgressProxyIpPoolsRequestTag
}

type ListEgressProxyIpPoolsRequest struct {
	// Filters by egress proxy gateway ID.
	EgressProxyGatewayIds []*string `json:"EgressProxyGatewayIds,omitempty" xml:"EgressProxyGatewayIds,omitempty" type:"Repeated"`
	// Filters by egress proxy IP pool ID.
	EgressProxyIpPoolIds []*string `json:"EgressProxyIpPoolIds,omitempty" xml:"EgressProxyIpPoolIds,omitempty" type:"Repeated"`
	// Filters by egress proxy IP pool name.
	EgressProxyIpPoolNames []*string `json:"EgressProxyIpPoolNames,omitempty" xml:"EgressProxyIpPoolNames,omitempty" type:"Repeated"`
	// The maximum number of entries to return per page during paging. Valid values: 1 to 1000. Default value: 20.
	//
	// example:
	//
	// 12
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - For the first query or when no next query is required, leave this parameter empty.
	//
	// - If a next query is required, set this parameter to the NextToken value returned from the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXG****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of entries to skip during paging. Default value: 0.
	//
	// example:
	//
	// 1
	Skip *int32 `json:"Skip,omitempty" xml:"Skip,omitempty"`
	// Filters by the status of the egress proxy IP pool.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Filters by tag.
	Tag []*ListEgressProxyIpPoolsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s ListEgressProxyIpPoolsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyIpPoolsRequest) GoString() string {
	return s.String()
}

func (s *ListEgressProxyIpPoolsRequest) GetEgressProxyGatewayIds() []*string {
	return s.EgressProxyGatewayIds
}

func (s *ListEgressProxyIpPoolsRequest) GetEgressProxyIpPoolIds() []*string {
	return s.EgressProxyIpPoolIds
}

func (s *ListEgressProxyIpPoolsRequest) GetEgressProxyIpPoolNames() []*string {
	return s.EgressProxyIpPoolNames
}

func (s *ListEgressProxyIpPoolsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEgressProxyIpPoolsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEgressProxyIpPoolsRequest) GetSkip() *int32 {
	return s.Skip
}

func (s *ListEgressProxyIpPoolsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListEgressProxyIpPoolsRequest) GetTag() []*ListEgressProxyIpPoolsRequestTag {
	return s.Tag
}

func (s *ListEgressProxyIpPoolsRequest) SetEgressProxyGatewayIds(v []*string) *ListEgressProxyIpPoolsRequest {
	s.EgressProxyGatewayIds = v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetEgressProxyIpPoolIds(v []*string) *ListEgressProxyIpPoolsRequest {
	s.EgressProxyIpPoolIds = v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetEgressProxyIpPoolNames(v []*string) *ListEgressProxyIpPoolsRequest {
	s.EgressProxyIpPoolNames = v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetMaxResults(v int32) *ListEgressProxyIpPoolsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetNextToken(v string) *ListEgressProxyIpPoolsRequest {
	s.NextToken = &v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetSkip(v int32) *ListEgressProxyIpPoolsRequest {
	s.Skip = &v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetStatus(v string) *ListEgressProxyIpPoolsRequest {
	s.Status = &v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) SetTag(v []*ListEgressProxyIpPoolsRequestTag) *ListEgressProxyIpPoolsRequest {
	s.Tag = v
	return s
}

func (s *ListEgressProxyIpPoolsRequest) Validate() error {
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

type ListEgressProxyIpPoolsRequestTag struct {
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

func (s ListEgressProxyIpPoolsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListEgressProxyIpPoolsRequestTag) GoString() string {
	return s.String()
}

func (s *ListEgressProxyIpPoolsRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListEgressProxyIpPoolsRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListEgressProxyIpPoolsRequestTag) SetKey(v string) *ListEgressProxyIpPoolsRequestTag {
	s.Key = &v
	return s
}

func (s *ListEgressProxyIpPoolsRequestTag) SetValue(v string) *ListEgressProxyIpPoolsRequestTag {
	s.Value = &v
	return s
}

func (s *ListEgressProxyIpPoolsRequestTag) Validate() error {
	return dara.Validate(s)
}
