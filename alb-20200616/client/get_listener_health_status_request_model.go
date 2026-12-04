// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetListenerHealthStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncludeRule(v bool) *GetListenerHealthStatusRequest
	GetIncludeRule() *bool
	SetListenerId(v string) *GetListenerHealthStatusRequest
	GetListenerId() *string
	SetMaxResults(v int64) *GetListenerHealthStatusRequest
	GetMaxResults() *int64
	SetNextToken(v string) *GetListenerHealthStatusRequest
	GetNextToken() *string
}

type GetListenerHealthStatusRequest struct {
	// Specifies whether to include the health check results of forwarding rules. Valid values:
	//
	// - **true**: Include the results.
	//
	// - **false*	- (default): Do not include the results.
	//
	// example:
	//
	// true
	IncludeRule *bool `json:"IncludeRule,omitempty" xml:"IncludeRule,omitempty"`
	// The listener ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-o4u54y73wq7b******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The maximum number of entries to return per page in a paginated query. Valid values: **1*	- to **30**. Default value: **20**.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// Specifies whether there is a token for the next query. Valid values:
	//
	// - For the first query or when no next query exists, leave this parameter empty.
	//
	// - If a next query exists, set this parameter to the **NextToken*	- value returned by the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s GetListenerHealthStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusRequest) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusRequest) GetIncludeRule() *bool {
	return s.IncludeRule
}

func (s *GetListenerHealthStatusRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *GetListenerHealthStatusRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *GetListenerHealthStatusRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *GetListenerHealthStatusRequest) SetIncludeRule(v bool) *GetListenerHealthStatusRequest {
	s.IncludeRule = &v
	return s
}

func (s *GetListenerHealthStatusRequest) SetListenerId(v string) *GetListenerHealthStatusRequest {
	s.ListenerId = &v
	return s
}

func (s *GetListenerHealthStatusRequest) SetMaxResults(v int64) *GetListenerHealthStatusRequest {
	s.MaxResults = &v
	return s
}

func (s *GetListenerHealthStatusRequest) SetNextToken(v string) *GetListenerHealthStatusRequest {
	s.NextToken = &v
	return s
}

func (s *GetListenerHealthStatusRequest) Validate() error {
	return dara.Validate(s)
}
