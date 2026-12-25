// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLoadAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *LoadAgentSessionRequest
	GetId() *string
	SetJsonrpc(v string) *LoadAgentSessionRequest
	GetJsonrpc() *string
	SetParams(v *LoadAgentSessionRequestParams) *LoadAgentSessionRequest
	GetParams() *LoadAgentSessionRequestParams
}

type LoadAgentSessionRequest struct {
	// The ID provided by the requester, which is echoed back as is.
	//
	// example:
	//
	// 4as3dasf654a
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version. Set the value to 2.0.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The business parameters.
	Params *LoadAgentSessionRequestParams `json:"Params,omitempty" xml:"Params,omitempty" type:"Struct"`
}

func (s LoadAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s LoadAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *LoadAgentSessionRequest) GetId() *string {
	return s.Id
}

func (s *LoadAgentSessionRequest) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *LoadAgentSessionRequest) GetParams() *LoadAgentSessionRequestParams {
	return s.Params
}

func (s *LoadAgentSessionRequest) SetId(v string) *LoadAgentSessionRequest {
	s.Id = &v
	return s
}

func (s *LoadAgentSessionRequest) SetJsonrpc(v string) *LoadAgentSessionRequest {
	s.Jsonrpc = &v
	return s
}

func (s *LoadAgentSessionRequest) SetParams(v *LoadAgentSessionRequestParams) *LoadAgentSessionRequest {
	s.Params = v
	return s
}

func (s *LoadAgentSessionRequest) Validate() error {
	if s.Params != nil {
		if err := s.Params.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LoadAgentSessionRequestParams struct {
	// The ACP extension parameters for DataWorks.
	Meta *LoadAgentSessionRequestParamsMeta `json:"Meta,omitempty" xml:"Meta,omitempty" type:"Struct"`
	// The ID of the target session. If the session does not exist, an SSE error frame is returned.
	//
	// example:
	//
	// sess_0f12abc34
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s LoadAgentSessionRequestParams) String() string {
	return dara.Prettify(s)
}

func (s LoadAgentSessionRequestParams) GoString() string {
	return s.String()
}

func (s *LoadAgentSessionRequestParams) GetMeta() *LoadAgentSessionRequestParamsMeta {
	return s.Meta
}

func (s *LoadAgentSessionRequestParams) GetSessionId() *string {
	return s.SessionId
}

func (s *LoadAgentSessionRequestParams) SetMeta(v *LoadAgentSessionRequestParamsMeta) *LoadAgentSessionRequestParams {
	s.Meta = v
	return s
}

func (s *LoadAgentSessionRequestParams) SetSessionId(v string) *LoadAgentSessionRequestParams {
	s.SessionId = &v
	return s
}

func (s *LoadAgentSessionRequestParams) Validate() error {
	if s.Meta != nil {
		if err := s.Meta.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type LoadAgentSessionRequestParamsMeta struct {
	// In a resumable transfer scenario, pulls subsequent SSE output from the specified position.
	//
	// example:
	//
	// 10000
	BeginLogOffset *int64 `json:"BeginLogOffset,omitempty" xml:"BeginLogOffset,omitempty"`
	// Specifies whether to query the pending interaction status. If you set this parameter to true, the system attempts to return hasActivePrompt and pendingInteractions in the Result._meta of the final history frame to verify unanswered questions or pending approval requests when resuming a session. If this parameter is omitted or set to false, the original loading behavior applies. The history can still be returned when the status query is unavailable. The absence of status fields indicates that the status is unknown. An empty list in an archived snapshot does not indicate that there are no pending interaction requests.
	//
	// example:
	//
	// true
	IncludePendingInteractions *bool `json:"IncludePendingInteractions,omitempty" xml:"IncludePendingInteractions,omitempty"`
	// Specifies whether the scenario is a resumable transfer. In scenarios where the SSE stream is unstable, such as network instability causing the SSE stream to be interrupted, you can use this flag to indicate that SSE return data should be repulled from the breakpoint position.
	//
	// example:
	//
	// true
	IsReload *bool `json:"IsReload,omitempty" xml:"IsReload,omitempty"`
}

func (s LoadAgentSessionRequestParamsMeta) String() string {
	return dara.Prettify(s)
}

func (s LoadAgentSessionRequestParamsMeta) GoString() string {
	return s.String()
}

func (s *LoadAgentSessionRequestParamsMeta) GetBeginLogOffset() *int64 {
	return s.BeginLogOffset
}

func (s *LoadAgentSessionRequestParamsMeta) GetIncludePendingInteractions() *bool {
	return s.IncludePendingInteractions
}

func (s *LoadAgentSessionRequestParamsMeta) GetIsReload() *bool {
	return s.IsReload
}

func (s *LoadAgentSessionRequestParamsMeta) SetBeginLogOffset(v int64) *LoadAgentSessionRequestParamsMeta {
	s.BeginLogOffset = &v
	return s
}

func (s *LoadAgentSessionRequestParamsMeta) SetIncludePendingInteractions(v bool) *LoadAgentSessionRequestParamsMeta {
	s.IncludePendingInteractions = &v
	return s
}

func (s *LoadAgentSessionRequestParamsMeta) SetIsReload(v bool) *LoadAgentSessionRequestParamsMeta {
	s.IsReload = &v
	return s
}

func (s *LoadAgentSessionRequestParamsMeta) Validate() error {
	return dara.Validate(s)
}
