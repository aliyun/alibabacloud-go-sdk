// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListListenersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetListenerIds(v []*string) *ListListenersRequest
	GetListenerIds() []*string
	SetListenerProtocol(v string) *ListListenersRequest
	GetListenerProtocol() *string
	SetLoadBalancerIds(v []*string) *ListListenersRequest
	GetLoadBalancerIds() []*string
	SetMaxResults(v int32) *ListListenersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListListenersRequest
	GetNextToken() *string
	SetTag(v []*ListListenersRequestTag) *ListListenersRequest
	GetTag() []*ListListenersRequestTag
}

type ListListenersRequest struct {
	// The listener instance IDs. You can specify up to 20 listener instance IDs.
	ListenerIds []*string `json:"ListenerIds,omitempty" xml:"ListenerIds,omitempty" type:"Repeated"`
	// The listener protocol used for filtering. Valid values:
	//
	// - **HTTP**: The protocol type is HTTP.
	//
	// - **HTTPS**: The protocol type is HTTPS.
	//
	// - **QUIC**: The protocol type is QUIC.
	//
	// example:
	//
	// HTTP
	ListenerProtocol *string `json:"ListenerProtocol,omitempty" xml:"ListenerProtocol,omitempty"`
	// The Application Load Balancing instance IDs. You can specify up to 20 instance IDs.
	LoadBalancerIds []*string `json:"LoadBalancerIds,omitempty" xml:"LoadBalancerIds,omitempty" type:"Repeated"`
	// The maximum number of entries to return in a single call. This parameter is optional. Valid values: **1*	- to **100**. Default value: **20**.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that indicates whether a subsequent query is available. Valid values:
	//
	// - Leave this parameter empty for the first query or when no subsequent query is required.
	//
	// - For a subsequent query, set this parameter to the **NextToken*	- value returned by the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I4FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The tags.
	Tag []*ListListenersRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s ListListenersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListListenersRequest) GoString() string {
	return s.String()
}

func (s *ListListenersRequest) GetListenerIds() []*string {
	return s.ListenerIds
}

func (s *ListListenersRequest) GetListenerProtocol() *string {
	return s.ListenerProtocol
}

func (s *ListListenersRequest) GetLoadBalancerIds() []*string {
	return s.LoadBalancerIds
}

func (s *ListListenersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListListenersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListListenersRequest) GetTag() []*ListListenersRequestTag {
	return s.Tag
}

func (s *ListListenersRequest) SetListenerIds(v []*string) *ListListenersRequest {
	s.ListenerIds = v
	return s
}

func (s *ListListenersRequest) SetListenerProtocol(v string) *ListListenersRequest {
	s.ListenerProtocol = &v
	return s
}

func (s *ListListenersRequest) SetLoadBalancerIds(v []*string) *ListListenersRequest {
	s.LoadBalancerIds = v
	return s
}

func (s *ListListenersRequest) SetMaxResults(v int32) *ListListenersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListListenersRequest) SetNextToken(v string) *ListListenersRequest {
	s.NextToken = &v
	return s
}

func (s *ListListenersRequest) SetTag(v []*ListListenersRequestTag) *ListListenersRequest {
	s.Tag = v
	return s
}

func (s *ListListenersRequest) Validate() error {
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

type ListListenersRequestTag struct {
	// The tag key. The key can be up to 128 characters in length. It cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 128 characters in length. It cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListListenersRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListListenersRequestTag) GoString() string {
	return s.String()
}

func (s *ListListenersRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListListenersRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListListenersRequestTag) SetKey(v string) *ListListenersRequestTag {
	s.Key = &v
	return s
}

func (s *ListListenersRequestTag) SetValue(v string) *ListListenersRequestTag {
	s.Value = &v
	return s
}

func (s *ListListenersRequestTag) Validate() error {
	return dara.Validate(s)
}
