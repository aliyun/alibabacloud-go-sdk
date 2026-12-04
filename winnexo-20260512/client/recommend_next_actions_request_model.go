// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecommendNextActionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RecommendNextActionsRequest
	GetAppToken() *string
	SetCustomPrompt(v string) *RecommendNextActionsRequest
	GetCustomPrompt() *string
	SetOpsUserCode(v string) *RecommendNextActionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RecommendNextActionsRequest
	GetOpsUserId() *string
	SetOutputType(v string) *RecommendNextActionsRequest
	GetOutputType() *string
	SetRecentMessageCount(v int64) *RecommendNextActionsRequest
	GetRecentMessageCount() *int64
	SetSessionId(v string) *RecommendNextActionsRequest
	GetSessionId() *string
	SetTenantId(v string) *RecommendNextActionsRequest
	GetTenantId() *string
}

type RecommendNextActionsRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The extraction instruction.
	//
	// example:
	//
	// Recommend only next steps related to data analysis
	CustomPrompt *string `json:"customPrompt,omitempty" xml:"customPrompt,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The output type: conversation, skill, or task.
	//
	// example:
	//
	// followUpOnly
	OutputType *string `json:"outputType,omitempty" xml:"outputType,omitempty"`
	// The number of recent messages used to assemble the contextual information.
	//
	// example:
	//
	// 10
	RecentMessageCount *int64 `json:"recentMessageCount,omitempty" xml:"recentMessageCount,omitempty"`
	// The session ID used for filtering. If specified, all Active and Expired status information associated with this session is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, pass this parameter explicitly by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RecommendNextActionsRequest) String() string {
	return dara.Prettify(s)
}

func (s RecommendNextActionsRequest) GoString() string {
	return s.String()
}

func (s *RecommendNextActionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RecommendNextActionsRequest) GetCustomPrompt() *string {
	return s.CustomPrompt
}

func (s *RecommendNextActionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RecommendNextActionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RecommendNextActionsRequest) GetOutputType() *string {
	return s.OutputType
}

func (s *RecommendNextActionsRequest) GetRecentMessageCount() *int64 {
	return s.RecentMessageCount
}

func (s *RecommendNextActionsRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *RecommendNextActionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RecommendNextActionsRequest) SetAppToken(v string) *RecommendNextActionsRequest {
	s.AppToken = &v
	return s
}

func (s *RecommendNextActionsRequest) SetCustomPrompt(v string) *RecommendNextActionsRequest {
	s.CustomPrompt = &v
	return s
}

func (s *RecommendNextActionsRequest) SetOpsUserCode(v string) *RecommendNextActionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RecommendNextActionsRequest) SetOpsUserId(v string) *RecommendNextActionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *RecommendNextActionsRequest) SetOutputType(v string) *RecommendNextActionsRequest {
	s.OutputType = &v
	return s
}

func (s *RecommendNextActionsRequest) SetRecentMessageCount(v int64) *RecommendNextActionsRequest {
	s.RecentMessageCount = &v
	return s
}

func (s *RecommendNextActionsRequest) SetSessionId(v string) *RecommendNextActionsRequest {
	s.SessionId = &v
	return s
}

func (s *RecommendNextActionsRequest) SetTenantId(v string) *RecommendNextActionsRequest {
	s.TenantId = &v
	return s
}

func (s *RecommendNextActionsRequest) Validate() error {
	return dara.Validate(s)
}
