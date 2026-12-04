// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReparseSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ReparseSourceRequest
	GetAppToken() *string
	SetForceSync(v bool) *ReparseSourceRequest
	GetForceSync() *bool
	SetOpsUserCode(v string) *ReparseSourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ReparseSourceRequest
	GetOpsUserId() *string
	SetSourceId(v string) *ReparseSourceRequest
	GetSourceId() *string
	SetTenantId(v string) *ReparseSourceRequest
	GetTenantId() *string
}

type ReparseSourceRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// Specifies whether to synchronously wait for the reparsing to complete. Default value: false, which indicates asynchronous queue processing.
	//
	// example:
	//
	// false
	ForceSync *bool `json:"forceSync,omitempty" xml:"forceSync,omitempty"`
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
	// The ID of the data source to be reparsed. The ID is unique within the tenant.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter and is explicitly passed by winnexo-cli through --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ReparseSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s ReparseSourceRequest) GoString() string {
	return s.String()
}

func (s *ReparseSourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ReparseSourceRequest) GetForceSync() *bool {
	return s.ForceSync
}

func (s *ReparseSourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ReparseSourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ReparseSourceRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *ReparseSourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ReparseSourceRequest) SetAppToken(v string) *ReparseSourceRequest {
	s.AppToken = &v
	return s
}

func (s *ReparseSourceRequest) SetForceSync(v bool) *ReparseSourceRequest {
	s.ForceSync = &v
	return s
}

func (s *ReparseSourceRequest) SetOpsUserCode(v string) *ReparseSourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ReparseSourceRequest) SetOpsUserId(v string) *ReparseSourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *ReparseSourceRequest) SetSourceId(v string) *ReparseSourceRequest {
	s.SourceId = &v
	return s
}

func (s *ReparseSourceRequest) SetTenantId(v string) *ReparseSourceRequest {
	s.TenantId = &v
	return s
}

func (s *ReparseSourceRequest) Validate() error {
	return dara.Validate(s)
}
