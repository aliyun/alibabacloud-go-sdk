// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGraphSchemaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetGraphSchemaRequest
	GetAppToken() *string
	SetGraphName(v string) *GetGraphSchemaRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *GetGraphSchemaRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetGraphSchemaRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetGraphSchemaRequest
	GetTenantId() *string
}

type GetGraphSchemaRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the graph. You can call listGraphs to obtain the graph name.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The effective tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 21577
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetGraphSchemaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGraphSchemaRequest) GoString() string {
	return s.String()
}

func (s *GetGraphSchemaRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetGraphSchemaRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *GetGraphSchemaRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetGraphSchemaRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetGraphSchemaRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetGraphSchemaRequest) SetAppToken(v string) *GetGraphSchemaRequest {
	s.AppToken = &v
	return s
}

func (s *GetGraphSchemaRequest) SetGraphName(v string) *GetGraphSchemaRequest {
	s.GraphName = &v
	return s
}

func (s *GetGraphSchemaRequest) SetOpsUserCode(v string) *GetGraphSchemaRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetGraphSchemaRequest) SetOpsUserId(v string) *GetGraphSchemaRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetGraphSchemaRequest) SetTenantId(v string) *GetGraphSchemaRequest {
	s.TenantId = &v
	return s
}

func (s *GetGraphSchemaRequest) Validate() error {
	return dara.Validate(s)
}
