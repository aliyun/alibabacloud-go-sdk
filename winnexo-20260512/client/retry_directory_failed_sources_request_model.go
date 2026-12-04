// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryDirectoryFailedSourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RetryDirectoryFailedSourcesRequest
	GetAppToken() *string
	SetDirectoryId(v string) *RetryDirectoryFailedSourcesRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *RetryDirectoryFailedSourcesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RetryDirectoryFailedSourcesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RetryDirectoryFailedSourcesRequest
	GetTenantId() *string
}

type RetryDirectoryFailedSourcesRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by `opsUserId` or `opsUserCode`.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The enterprise knowledge base directory ID, which recursively includes failed resources in subdirectories.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as `source_uid`.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as `winnexo_uid`.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, this parameter is explicitly passed by using the `--tenant-id` option.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RetryDirectoryFailedSourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryDirectoryFailedSourcesRequest) GoString() string {
	return s.String()
}

func (s *RetryDirectoryFailedSourcesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RetryDirectoryFailedSourcesRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *RetryDirectoryFailedSourcesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RetryDirectoryFailedSourcesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RetryDirectoryFailedSourcesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RetryDirectoryFailedSourcesRequest) SetAppToken(v string) *RetryDirectoryFailedSourcesRequest {
	s.AppToken = &v
	return s
}

func (s *RetryDirectoryFailedSourcesRequest) SetDirectoryId(v string) *RetryDirectoryFailedSourcesRequest {
	s.DirectoryId = &v
	return s
}

func (s *RetryDirectoryFailedSourcesRequest) SetOpsUserCode(v string) *RetryDirectoryFailedSourcesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RetryDirectoryFailedSourcesRequest) SetOpsUserId(v string) *RetryDirectoryFailedSourcesRequest {
	s.OpsUserId = &v
	return s
}

func (s *RetryDirectoryFailedSourcesRequest) SetTenantId(v string) *RetryDirectoryFailedSourcesRequest {
	s.TenantId = &v
	return s
}

func (s *RetryDirectoryFailedSourcesRequest) Validate() error {
	return dara.Validate(s)
}
