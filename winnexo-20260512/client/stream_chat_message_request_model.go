// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStreamChatMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *StreamChatMessageRequest
	GetAppToken() *string
	SetLastEventId(v string) *StreamChatMessageRequest
	GetLastEventId() *string
	SetOpsUserCode(v string) *StreamChatMessageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *StreamChatMessageRequest
	GetOpsUserId() *string
	SetTenantId(v string) *StreamChatMessageRequest
	GetTenantId() *string
}

type StreamChatMessageRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the last received Server-Sent Events (SSE) event, used for resuming the stream after a disconnection. If not specified, the full stream is replayed from the beginning.
	//
	// example:
	//
	// 5-1683456789012
	LastEventId *string `json:"lastEventId,omitempty" xml:"lastEventId,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s StreamChatMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s StreamChatMessageRequest) GoString() string {
	return s.String()
}

func (s *StreamChatMessageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *StreamChatMessageRequest) GetLastEventId() *string {
	return s.LastEventId
}

func (s *StreamChatMessageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *StreamChatMessageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *StreamChatMessageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *StreamChatMessageRequest) SetAppToken(v string) *StreamChatMessageRequest {
	s.AppToken = &v
	return s
}

func (s *StreamChatMessageRequest) SetLastEventId(v string) *StreamChatMessageRequest {
	s.LastEventId = &v
	return s
}

func (s *StreamChatMessageRequest) SetOpsUserCode(v string) *StreamChatMessageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *StreamChatMessageRequest) SetOpsUserId(v string) *StreamChatMessageRequest {
	s.OpsUserId = &v
	return s
}

func (s *StreamChatMessageRequest) SetTenantId(v string) *StreamChatMessageRequest {
	s.TenantId = &v
	return s
}

func (s *StreamChatMessageRequest) Validate() error {
	return dara.Validate(s)
}
