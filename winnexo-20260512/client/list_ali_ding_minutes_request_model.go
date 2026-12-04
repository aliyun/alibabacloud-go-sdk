// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAliDingMinutesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAliDingMinutesRequest
	GetAppToken() *string
	SetCursor(v string) *ListAliDingMinutesRequest
	GetCursor() *string
	SetEndTime(v string) *ListAliDingMinutesRequest
	GetEndTime() *string
	SetOpsUserCode(v string) *ListAliDingMinutesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAliDingMinutesRequest
	GetOpsUserId() *string
	SetPageSize(v int32) *ListAliDingMinutesRequest
	GetPageSize() *int32
	SetStartTime(v string) *ListAliDingMinutesRequest
	GetStartTime() *string
	SetTenantId(v string) *ListAliDingMinutesRequest
	GetTenantId() *string
}

type ListAliDingMinutesRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The cursor for paging. Set the value to 0 for the first request, and then use the **nextCursor*	- value returned in the response parameter for subsequent requests.
	//
	// example:
	//
	// opaque-next-cursor
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// The actual end timestamp of the live stream, in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-08T23:59:59+08:00
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the Winnexo platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The start time of the query. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-09-01T00:00:00+08:00
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The tenant ID. This is a common parameter and is explicitly passed by using the --tenant-id option in winnexo-cli.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAliDingMinutesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAliDingMinutesRequest) GoString() string {
	return s.String()
}

func (s *ListAliDingMinutesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAliDingMinutesRequest) GetCursor() *string {
	return s.Cursor
}

func (s *ListAliDingMinutesRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListAliDingMinutesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAliDingMinutesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAliDingMinutesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAliDingMinutesRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListAliDingMinutesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAliDingMinutesRequest) SetAppToken(v string) *ListAliDingMinutesRequest {
	s.AppToken = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetCursor(v string) *ListAliDingMinutesRequest {
	s.Cursor = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetEndTime(v string) *ListAliDingMinutesRequest {
	s.EndTime = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetOpsUserCode(v string) *ListAliDingMinutesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetOpsUserId(v string) *ListAliDingMinutesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetPageSize(v int32) *ListAliDingMinutesRequest {
	s.PageSize = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetStartTime(v string) *ListAliDingMinutesRequest {
	s.StartTime = &v
	return s
}

func (s *ListAliDingMinutesRequest) SetTenantId(v string) *ListAliDingMinutesRequest {
	s.TenantId = &v
	return s
}

func (s *ListAliDingMinutesRequest) Validate() error {
	return dara.Validate(s)
}
