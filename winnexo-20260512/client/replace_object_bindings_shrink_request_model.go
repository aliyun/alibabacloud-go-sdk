// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceObjectBindingsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ReplaceObjectBindingsShrinkRequest
	GetAppToken() *string
	SetObjectBindingsShrink(v string) *ReplaceObjectBindingsShrinkRequest
	GetObjectBindingsShrink() *string
	SetOpsUserCode(v string) *ReplaceObjectBindingsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ReplaceObjectBindingsShrinkRequest
	GetOpsUserId() *string
	SetSourceId(v string) *ReplaceObjectBindingsShrinkRequest
	GetSourceId() *string
	SetTenantId(v string) *ReplaceObjectBindingsShrinkRequest
	GetTenantId() *string
}

type ReplaceObjectBindingsShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The new list of object bindings for full replacement. Pass an empty list to clear all bindings.
	//
	// This parameter is required.
	ObjectBindingsShrink *string `json:"objectBindings,omitempty" xml:"objectBindings,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the personal FILE data source whose object bindings are to be replaced. The ID is unique within the tenant.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, pass it explicitly by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ReplaceObjectBindingsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceObjectBindingsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ReplaceObjectBindingsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ReplaceObjectBindingsShrinkRequest) GetObjectBindingsShrink() *string {
	return s.ObjectBindingsShrink
}

func (s *ReplaceObjectBindingsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ReplaceObjectBindingsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ReplaceObjectBindingsShrinkRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *ReplaceObjectBindingsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ReplaceObjectBindingsShrinkRequest) SetAppToken(v string) *ReplaceObjectBindingsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *ReplaceObjectBindingsShrinkRequest) SetObjectBindingsShrink(v string) *ReplaceObjectBindingsShrinkRequest {
	s.ObjectBindingsShrink = &v
	return s
}

func (s *ReplaceObjectBindingsShrinkRequest) SetOpsUserCode(v string) *ReplaceObjectBindingsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ReplaceObjectBindingsShrinkRequest) SetOpsUserId(v string) *ReplaceObjectBindingsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *ReplaceObjectBindingsShrinkRequest) SetSourceId(v string) *ReplaceObjectBindingsShrinkRequest {
	s.SourceId = &v
	return s
}

func (s *ReplaceObjectBindingsShrinkRequest) SetTenantId(v string) *ReplaceObjectBindingsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *ReplaceObjectBindingsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
