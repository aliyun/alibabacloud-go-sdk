// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentIMChannelsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannelType(v string) *ListAgentIMChannelsRequest
	GetChannelType() *string
	SetMaxResults(v int32) *ListAgentIMChannelsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAgentIMChannelsRequest
	GetNextToken() *string
	SetServiceEndpointId(v string) *ListAgentIMChannelsRequest
	GetServiceEndpointId() *string
	SetStatus(v string) *ListAgentIMChannelsRequest
	GetStatus() *string
}

type ListAgentIMChannelsRequest struct {
	// The IM channel type. Valid values: DINGTALK (DingTalk), FEISHU (Lark), and WECOM (WeCom).
	//
	// example:
	//
	// DINGTALK
	ChannelType *string `json:"channelType,omitempty" xml:"channelType,omitempty"`
	// The maximum number of entries to return on a single page. Default value: 20. Valid values: 1 to 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. You do not need to specify this parameter for the first call. For subsequent calls, use the nextToken value returned in the previous response.
	//
	// example:
	//
	// next-token-1
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Filters the results by the destination endpoint currently configured for the channel, excluding original endpoints retained only by rebind snapshots. If this parameter is not specified, all channels of the agent are queried.
	//
	// example:
	//
	// se-123456
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
	// The IM channel status. Valid values: CREATING (Creating), READY (Ready), UPDATING (Updating), FAILED (Failed), DELETING (Deleting), and DELETE_FAILED (Delete failed).
	//
	// example:
	//
	// READY
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListAgentIMChannelsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentIMChannelsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentIMChannelsRequest) GetChannelType() *string {
	return s.ChannelType
}

func (s *ListAgentIMChannelsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentIMChannelsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentIMChannelsRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *ListAgentIMChannelsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListAgentIMChannelsRequest) SetChannelType(v string) *ListAgentIMChannelsRequest {
	s.ChannelType = &v
	return s
}

func (s *ListAgentIMChannelsRequest) SetMaxResults(v int32) *ListAgentIMChannelsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAgentIMChannelsRequest) SetNextToken(v string) *ListAgentIMChannelsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAgentIMChannelsRequest) SetServiceEndpointId(v string) *ListAgentIMChannelsRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *ListAgentIMChannelsRequest) SetStatus(v string) *ListAgentIMChannelsRequest {
	s.Status = &v
	return s
}

func (s *ListAgentIMChannelsRequest) Validate() error {
	return dara.Validate(s)
}
