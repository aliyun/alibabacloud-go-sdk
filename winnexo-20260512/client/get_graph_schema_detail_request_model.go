// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGraphSchemaDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetGraphSchemaDetailRequest
	GetAppToken() *string
	SetGraphName(v string) *GetGraphSchemaDetailRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *GetGraphSchemaDetailRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetGraphSchemaDetailRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetGraphSchemaDetailRequest
	GetTenantId() *string
}

type GetGraphSchemaDetailRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the graph.
	//
	// This parameter is required.
	//
	// example:
	//
	// crm_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. If you use winnexo-cli, explicitly specify this parameter by using `--tenant-id`.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetGraphSchemaDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGraphSchemaDetailRequest) GoString() string {
	return s.String()
}

func (s *GetGraphSchemaDetailRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetGraphSchemaDetailRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *GetGraphSchemaDetailRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetGraphSchemaDetailRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetGraphSchemaDetailRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetGraphSchemaDetailRequest) SetAppToken(v string) *GetGraphSchemaDetailRequest {
	s.AppToken = &v
	return s
}

func (s *GetGraphSchemaDetailRequest) SetGraphName(v string) *GetGraphSchemaDetailRequest {
	s.GraphName = &v
	return s
}

func (s *GetGraphSchemaDetailRequest) SetOpsUserCode(v string) *GetGraphSchemaDetailRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetGraphSchemaDetailRequest) SetOpsUserId(v string) *GetGraphSchemaDetailRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetGraphSchemaDetailRequest) SetTenantId(v string) *GetGraphSchemaDetailRequest {
	s.TenantId = &v
	return s
}

func (s *GetGraphSchemaDetailRequest) Validate() error {
	return dara.Validate(s)
}
