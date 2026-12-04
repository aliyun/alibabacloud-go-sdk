// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearOperatingObjectFavoritesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ClearOperatingObjectFavoritesRequest
	GetAppToken() *string
	SetGraphName(v string) *ClearOperatingObjectFavoritesRequest
	GetGraphName() *string
	SetObjectType(v string) *ClearOperatingObjectFavoritesRequest
	GetObjectType() *string
	SetOperatingObjectName(v string) *ClearOperatingObjectFavoritesRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *ClearOperatingObjectFavoritesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ClearOperatingObjectFavoritesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ClearOperatingObjectFavoritesRequest
	GetTenantId() *string
}

type ClearOperatingObjectFavoritesRequest struct {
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
	// crm
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The object type, such as customer. This parameter has a value when type is set to mention.
	//
	// This parameter is required.
	//
	// example:
	//
	// contract
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The name of the operating object, such as customer_1.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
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
	// The ID of the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ClearOperatingObjectFavoritesRequest) String() string {
	return dara.Prettify(s)
}

func (s ClearOperatingObjectFavoritesRequest) GoString() string {
	return s.String()
}

func (s *ClearOperatingObjectFavoritesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ClearOperatingObjectFavoritesRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *ClearOperatingObjectFavoritesRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *ClearOperatingObjectFavoritesRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *ClearOperatingObjectFavoritesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ClearOperatingObjectFavoritesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ClearOperatingObjectFavoritesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ClearOperatingObjectFavoritesRequest) SetAppToken(v string) *ClearOperatingObjectFavoritesRequest {
	s.AppToken = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) SetGraphName(v string) *ClearOperatingObjectFavoritesRequest {
	s.GraphName = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) SetObjectType(v string) *ClearOperatingObjectFavoritesRequest {
	s.ObjectType = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) SetOperatingObjectName(v string) *ClearOperatingObjectFavoritesRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) SetOpsUserCode(v string) *ClearOperatingObjectFavoritesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) SetOpsUserId(v string) *ClearOperatingObjectFavoritesRequest {
	s.OpsUserId = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) SetTenantId(v string) *ClearOperatingObjectFavoritesRequest {
	s.TenantId = &v
	return s
}

func (s *ClearOperatingObjectFavoritesRequest) Validate() error {
	return dara.Validate(s)
}
