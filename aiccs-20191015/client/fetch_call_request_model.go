// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchCallRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountName(v string) *FetchCallRequest
	GetAccountName() *string
	SetCallId(v string) *FetchCallRequest
	GetCallId() *string
	SetClientToken(v string) *FetchCallRequest
	GetClientToken() *string
	SetConnectionId(v string) *FetchCallRequest
	GetConnectionId() *string
	SetHoldConnectionId(v string) *FetchCallRequest
	GetHoldConnectionId() *string
	SetInstanceId(v string) *FetchCallRequest
	GetInstanceId() *string
	SetJobId(v string) *FetchCallRequest
	GetJobId() *string
}

type FetchCallRequest struct {
	// The name of the agent account, which is the logon name of the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123@123.com
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The acid in the WebSocket after an inbound call.
	//
	// example:
	//
	// 7719786
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The unique ID of the client request. This parameter is used to ensure idempotence. You can generate the ID by using a UUID.
	//
	// example:
	//
	// 46c1341e-2648-447a-9b11-70b6a298d94d
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The connection ID in the WebSocket after an inbound call.
	//
	// example:
	//
	// 7719788
	ConnectionId *string `json:"ConnectionId,omitempty" xml:"ConnectionId,omitempty"`
	// The hold connection ID in the WebSocket after an inbound call. This parameter is required only for a two-step transfer.
	//
	// example:
	//
	// 0
	HoldConnectionId *string `json:"HoldConnectionId,omitempty" xml:"HoldConnectionId,omitempty"`
	// The ID of the Artificial Intelligence Cloud Call Service (AICCS) instance. You can view the instance ID in the AICCS console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre-cn-***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The job ID in the WebSocket after an inbound call.
	//
	// example:
	//
	// 7719787
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
}

func (s FetchCallRequest) String() string {
	return dara.Prettify(s)
}

func (s FetchCallRequest) GoString() string {
	return s.String()
}

func (s *FetchCallRequest) GetAccountName() *string {
	return s.AccountName
}

func (s *FetchCallRequest) GetCallId() *string {
	return s.CallId
}

func (s *FetchCallRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *FetchCallRequest) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *FetchCallRequest) GetHoldConnectionId() *string {
	return s.HoldConnectionId
}

func (s *FetchCallRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *FetchCallRequest) GetJobId() *string {
	return s.JobId
}

func (s *FetchCallRequest) SetAccountName(v string) *FetchCallRequest {
	s.AccountName = &v
	return s
}

func (s *FetchCallRequest) SetCallId(v string) *FetchCallRequest {
	s.CallId = &v
	return s
}

func (s *FetchCallRequest) SetClientToken(v string) *FetchCallRequest {
	s.ClientToken = &v
	return s
}

func (s *FetchCallRequest) SetConnectionId(v string) *FetchCallRequest {
	s.ConnectionId = &v
	return s
}

func (s *FetchCallRequest) SetHoldConnectionId(v string) *FetchCallRequest {
	s.HoldConnectionId = &v
	return s
}

func (s *FetchCallRequest) SetInstanceId(v string) *FetchCallRequest {
	s.InstanceId = &v
	return s
}

func (s *FetchCallRequest) SetJobId(v string) *FetchCallRequest {
	s.JobId = &v
	return s
}

func (s *FetchCallRequest) Validate() error {
	return dara.Validate(s)
}
