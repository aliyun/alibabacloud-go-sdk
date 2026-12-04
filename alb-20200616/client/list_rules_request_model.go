// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *ListRulesRequest
	GetDirection() *string
	SetListenerIds(v []*string) *ListRulesRequest
	GetListenerIds() []*string
	SetLoadBalancerIds(v []*string) *ListRulesRequest
	GetLoadBalancerIds() []*string
	SetMaxResults(v int32) *ListRulesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListRulesRequest
	GetNextToken() *string
	SetRuleIds(v []*string) *ListRulesRequest
	GetRuleIds() []*string
	SetTag(v []*ListRulesRequestTag) *ListRulesRequest
	GetTag() []*ListRulesRequestTag
}

type ListRulesRequest struct {
	// The direction of the forwarding rule. Valid values:
	//
	// - **Request*	- (default): request type. Performs condition matching and corresponding processing on packets sent from the client to ALB.
	//
	// - **Response**: response type. Performs condition matching and corresponding processing on packets returned from backend server groups to ALB.
	//
	// >ALB Basic Edition instances do not support the Response type.
	//
	// example:
	//
	// Request
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The list of listener IDs. You can query up to 20 listeners at a time.
	ListenerIds []*string `json:"ListenerIds,omitempty" xml:"ListenerIds,omitempty" type:"Repeated"`
	// The list of load balancing instance IDs. You can query up to 20 instances at a time.
	LoadBalancerIds []*string `json:"LoadBalancerIds,omitempty" xml:"LoadBalancerIds,omitempty" type:"Repeated"`
	// The maximum number of data records to read in this request.
	//
	// Valid values: **1 to 100**.
	//
	// Default value: **20**, which indicates that no value is specified.
	//
	// > This parameter is optional.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token that is used in the next request to retrieve a new page of results. Valid values:
	//
	// - You do not need to specify this parameter for the first request or if no next query exists.
	//
	// - If a next query exists, set the value to the **NextToken*	- value returned in the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The list of forwarding rules. You can query up to 20 forwarding rules at a time.
	RuleIds []*string `json:"RuleIds,omitempty" xml:"RuleIds,omitempty" type:"Repeated"`
	// The tags.
	Tag []*ListRulesRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s ListRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRulesRequest) GoString() string {
	return s.String()
}

func (s *ListRulesRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListRulesRequest) GetListenerIds() []*string {
	return s.ListenerIds
}

func (s *ListRulesRequest) GetLoadBalancerIds() []*string {
	return s.LoadBalancerIds
}

func (s *ListRulesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListRulesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListRulesRequest) GetRuleIds() []*string {
	return s.RuleIds
}

func (s *ListRulesRequest) GetTag() []*ListRulesRequestTag {
	return s.Tag
}

func (s *ListRulesRequest) SetDirection(v string) *ListRulesRequest {
	s.Direction = &v
	return s
}

func (s *ListRulesRequest) SetListenerIds(v []*string) *ListRulesRequest {
	s.ListenerIds = v
	return s
}

func (s *ListRulesRequest) SetLoadBalancerIds(v []*string) *ListRulesRequest {
	s.LoadBalancerIds = v
	return s
}

func (s *ListRulesRequest) SetMaxResults(v int32) *ListRulesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListRulesRequest) SetNextToken(v string) *ListRulesRequest {
	s.NextToken = &v
	return s
}

func (s *ListRulesRequest) SetRuleIds(v []*string) *ListRulesRequest {
	s.RuleIds = v
	return s
}

func (s *ListRulesRequest) SetTag(v []*ListRulesRequestTag) *ListRulesRequest {
	s.Tag = v
	return s
}

func (s *ListRulesRequest) Validate() error {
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

type ListRulesRequestTag struct {
	// The tag key. The tag key can be up to 128 characters in length and cannot start with aliyun or acs:. It cannot contain http:// or https://.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The tag value can be up to 128 characters in length and cannot start with aliyun or acs:. It cannot contain http:// or https://.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListRulesRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListRulesRequestTag) GoString() string {
	return s.String()
}

func (s *ListRulesRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListRulesRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListRulesRequestTag) SetKey(v string) *ListRulesRequestTag {
	s.Key = &v
	return s
}

func (s *ListRulesRequestTag) SetValue(v string) *ListRulesRequestTag {
	s.Value = &v
	return s
}

func (s *ListRulesRequestTag) Validate() error {
	return dara.Validate(s)
}
