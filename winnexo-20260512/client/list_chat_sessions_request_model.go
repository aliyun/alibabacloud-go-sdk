// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChatSessionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListChatSessionsRequest
	GetAppToken() *string
	SetDigitalEmployeeName(v string) *ListChatSessionsRequest
	GetDigitalEmployeeName() *string
	SetKeyword(v string) *ListChatSessionsRequest
	GetKeyword() *string
	SetOpsUserCode(v string) *ListChatSessionsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListChatSessionsRequest
	GetOpsUserId() *string
	SetPage(v int32) *ListChatSessionsRequest
	GetPage() *int32
	SetPageSize(v int32) *ListChatSessionsRequest
	GetPageSize() *int32
	SetTenantId(v string) *ListChatSessionsRequest
	GetTenantId() *string
}

type ListChatSessionsRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The list of digital employee names. For compatibility with the legacy format, a single string can also be passed.
	//
	// example:
	//
	// string_value
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The keyword for the rule name, used for fuzzy match.
	//
	// example:
	//
	// Sample keyword
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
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
	// The page number. Default value: 1. The pages start from page 1.
	//
	// example:
	//
	// 1
	Page *int32 `json:"page,omitempty" xml:"page,omitempty"`
	// The maximum number of data records to return in this request.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The ID of the tenant to which the node belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListChatSessionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListChatSessionsRequest) GoString() string {
	return s.String()
}

func (s *ListChatSessionsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListChatSessionsRequest) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *ListChatSessionsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListChatSessionsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListChatSessionsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListChatSessionsRequest) GetPage() *int32 {
	return s.Page
}

func (s *ListChatSessionsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListChatSessionsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListChatSessionsRequest) SetAppToken(v string) *ListChatSessionsRequest {
	s.AppToken = &v
	return s
}

func (s *ListChatSessionsRequest) SetDigitalEmployeeName(v string) *ListChatSessionsRequest {
	s.DigitalEmployeeName = &v
	return s
}

func (s *ListChatSessionsRequest) SetKeyword(v string) *ListChatSessionsRequest {
	s.Keyword = &v
	return s
}

func (s *ListChatSessionsRequest) SetOpsUserCode(v string) *ListChatSessionsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListChatSessionsRequest) SetOpsUserId(v string) *ListChatSessionsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListChatSessionsRequest) SetPage(v int32) *ListChatSessionsRequest {
	s.Page = &v
	return s
}

func (s *ListChatSessionsRequest) SetPageSize(v int32) *ListChatSessionsRequest {
	s.PageSize = &v
	return s
}

func (s *ListChatSessionsRequest) SetTenantId(v string) *ListChatSessionsRequest {
	s.TenantId = &v
	return s
}

func (s *ListChatSessionsRequest) Validate() error {
	return dara.Validate(s)
}
