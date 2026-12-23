// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanMessagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListSessionScanMessagesRequest
	GetAppToken() *string
	SetBeforeFailedGenerationId(v string) *ListSessionScanMessagesRequest
	GetBeforeFailedGenerationId() *string
	SetBeforeMessageId(v string) *ListSessionScanMessagesRequest
	GetBeforeMessageId() *string
	SetOpsUserCode(v string) *ListSessionScanMessagesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListSessionScanMessagesRequest
	GetOpsUserId() *string
	SetPageSize(v int32) *ListSessionScanMessagesRequest
	GetPageSize() *int32
	SetTaskKey(v string) *ListSessionScanMessagesRequest
	GetTaskKey() *string
	SetTenantId(v string) *ListSessionScanMessagesRequest
	GetTenantId() *string
}

type ListSessionScanMessagesRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The pagination cursor for unaccepted turns. Set this parameter to the nextBeforeFailedGenerationId value returned from the previous page. Omit this parameter for the first query.
	//
	// example:
	//
	// gen-03
	BeforeFailedGenerationId *string `json:"beforeFailedGenerationId,omitempty" xml:"beforeFailedGenerationId,omitempty"`
	// The pagination cursor for messages. Set this parameter to the nextBeforeMessageId value returned from the previous page. Omit this parameter for the first query.
	//
	// example:
	//
	// msg-21
	BeforeMessageId *string `json:"beforeMessageId,omitempty" xml:"beforeMessageId,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The execution ID of a scan, which is returned by the run operation or the execution record list.
	//
	// This parameter is required.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListSessionScanMessagesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesRequest) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListSessionScanMessagesRequest) GetBeforeFailedGenerationId() *string {
	return s.BeforeFailedGenerationId
}

func (s *ListSessionScanMessagesRequest) GetBeforeMessageId() *string {
	return s.BeforeMessageId
}

func (s *ListSessionScanMessagesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListSessionScanMessagesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListSessionScanMessagesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSessionScanMessagesRequest) GetTaskKey() *string {
	return s.TaskKey
}

func (s *ListSessionScanMessagesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListSessionScanMessagesRequest) SetAppToken(v string) *ListSessionScanMessagesRequest {
	s.AppToken = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetBeforeFailedGenerationId(v string) *ListSessionScanMessagesRequest {
	s.BeforeFailedGenerationId = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetBeforeMessageId(v string) *ListSessionScanMessagesRequest {
	s.BeforeMessageId = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetOpsUserCode(v string) *ListSessionScanMessagesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetOpsUserId(v string) *ListSessionScanMessagesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetPageSize(v int32) *ListSessionScanMessagesRequest {
	s.PageSize = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetTaskKey(v string) *ListSessionScanMessagesRequest {
	s.TaskKey = &v
	return s
}

func (s *ListSessionScanMessagesRequest) SetTenantId(v string) *ListSessionScanMessagesRequest {
	s.TenantId = &v
	return s
}

func (s *ListSessionScanMessagesRequest) Validate() error {
	return dara.Validate(s)
}
