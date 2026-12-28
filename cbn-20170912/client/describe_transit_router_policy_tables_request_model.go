// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTransitRouterPolicyTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilter(v []*DescribeTransitRouterPolicyTablesRequestFilter) *DescribeTransitRouterPolicyTablesRequest
	GetFilter() []*DescribeTransitRouterPolicyTablesRequestFilter
	SetMaxResults(v int32) *DescribeTransitRouterPolicyTablesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeTransitRouterPolicyTablesRequest
	GetNextToken() *string
	SetTag(v []*DescribeTransitRouterPolicyTablesRequestTag) *DescribeTransitRouterPolicyTablesRequest
	GetTag() []*DescribeTransitRouterPolicyTablesRequestTag
	SetTransitRouterId(v string) *DescribeTransitRouterPolicyTablesRequest
	GetTransitRouterId() *string
}

type DescribeTransitRouterPolicyTablesRequest struct {
	// The filter conditions.
	//
	// You can specify up to 5 filter conditions at a time.
	Filter []*DescribeTransitRouterPolicyTablesRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The number of entries to return on each page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that is used to retrieve the next page of results. Valid values:
	//
	// If this is your first request or no subsequent request is to be sent, you do not need to specify this parameter.
	//
	// If a subsequent request is to be sent, set the value to the NextToken value returned from the previous API call.
	//
	// example:
	//
	// dd20****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The tag information.
	//
	// You can specify up to 20 tags at a time.
	Tag []*DescribeTransitRouterPolicyTablesRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the Enterprise Edition transit router.
	//
	// example:
	//
	// tr-uf654ttymmljlvh2x****
	TransitRouterId *string `json:"TransitRouterId,omitempty" xml:"TransitRouterId,omitempty"`
}

func (s DescribeTransitRouterPolicyTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTransitRouterPolicyTablesRequest) GoString() string {
	return s.String()
}

func (s *DescribeTransitRouterPolicyTablesRequest) GetFilter() []*DescribeTransitRouterPolicyTablesRequestFilter {
	return s.Filter
}

func (s *DescribeTransitRouterPolicyTablesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeTransitRouterPolicyTablesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeTransitRouterPolicyTablesRequest) GetTag() []*DescribeTransitRouterPolicyTablesRequestTag {
	return s.Tag
}

func (s *DescribeTransitRouterPolicyTablesRequest) GetTransitRouterId() *string {
	return s.TransitRouterId
}

func (s *DescribeTransitRouterPolicyTablesRequest) SetFilter(v []*DescribeTransitRouterPolicyTablesRequestFilter) *DescribeTransitRouterPolicyTablesRequest {
	s.Filter = v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequest) SetMaxResults(v int32) *DescribeTransitRouterPolicyTablesRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequest) SetNextToken(v string) *DescribeTransitRouterPolicyTablesRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequest) SetTag(v []*DescribeTransitRouterPolicyTablesRequestTag) *DescribeTransitRouterPolicyTablesRequest {
	s.Tag = v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequest) SetTransitRouterId(v string) *DescribeTransitRouterPolicyTablesRequest {
	s.TransitRouterId = &v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequest) Validate() error {
	if s.Filter != nil {
		for _, item := range s.Filter {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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

type DescribeTransitRouterPolicyTablesRequestFilter struct {
	// The filter condition. Valid values:
	//
	// PolicyTableId: the ID of the Cloud Enterprise Network (CEN) instance.
	//
	// By default, multiple filter conditions are connected by the AND operator. A resource matches the filter conditions only if it meets all of them.
	//
	// You can specify up to 5 filter conditions at a time.
	//
	// example:
	//
	// PolicyTableId
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the filter condition.
	//
	// Specify the filter value based on the Key parameter. You can specify multiple filter values for a single key. Multiple filter values are connected by the OR operator. A resource matches the filter condition if it meets any of the filter values.
	//
	// You can specify up to 5 filter values for a single filter condition.
	Value []*string `json:"Value,omitempty" xml:"Value,omitempty" type:"Repeated"`
}

func (s DescribeTransitRouterPolicyTablesRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s DescribeTransitRouterPolicyTablesRequestFilter) GoString() string {
	return s.String()
}

func (s *DescribeTransitRouterPolicyTablesRequestFilter) GetKey() *string {
	return s.Key
}

func (s *DescribeTransitRouterPolicyTablesRequestFilter) GetValue() []*string {
	return s.Value
}

func (s *DescribeTransitRouterPolicyTablesRequestFilter) SetKey(v string) *DescribeTransitRouterPolicyTablesRequestFilter {
	s.Key = &v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequestFilter) SetValue(v []*string) *DescribeTransitRouterPolicyTablesRequestFilter {
	s.Value = v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequestFilter) Validate() error {
	return dara.Validate(s)
}

type DescribeTransitRouterPolicyTablesRequestTag struct {
	// The tag key of the resource.
	//
	// The tag key cannot be an empty string. It can be up to 64 characters in length, and cannot start with aliyun or acs:. It cannot contain http:// or https://.
	//
	// You can specify up to 20 tag keys at a time.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource.
	//
	// The tag value can be an empty string or a string up to 128 characters in length. It cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// Each tag key corresponds to a tag value. You can specify up to 20 tag values at a time.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeTransitRouterPolicyTablesRequestTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeTransitRouterPolicyTablesRequestTag) GoString() string {
	return s.String()
}

func (s *DescribeTransitRouterPolicyTablesRequestTag) GetKey() *string {
	return s.Key
}

func (s *DescribeTransitRouterPolicyTablesRequestTag) GetValue() *string {
	return s.Value
}

func (s *DescribeTransitRouterPolicyTablesRequestTag) SetKey(v string) *DescribeTransitRouterPolicyTablesRequestTag {
	s.Key = &v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequestTag) SetValue(v string) *DescribeTransitRouterPolicyTablesRequestTag {
	s.Value = &v
	return s
}

func (s *DescribeTransitRouterPolicyTablesRequestTag) Validate() error {
	return dara.Validate(s)
}
