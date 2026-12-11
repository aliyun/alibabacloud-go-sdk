// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTogglePrimaryObjectFavoriteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *TogglePrimaryObjectFavoriteRequest
	GetAction() *string
	SetAppToken(v string) *TogglePrimaryObjectFavoriteRequest
	GetAppToken() *string
	SetObjectIds(v []*string) *TogglePrimaryObjectFavoriteRequest
	GetObjectIds() []*string
	SetObjectType(v string) *TogglePrimaryObjectFavoriteRequest
	GetObjectType() *string
	SetOperatingObjectName(v string) *TogglePrimaryObjectFavoriteRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *TogglePrimaryObjectFavoriteRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *TogglePrimaryObjectFavoriteRequest
	GetOpsUserId() *string
	SetTenantId(v string) *TogglePrimaryObjectFavoriteRequest
	GetTenantId() *string
}

type TogglePrimaryObjectFavoriteRequest struct {
	// The operation type. Valid values:
	//
	// - **1**: Add to whitelist.
	//
	// - **2**: Remove from whitelist.
	//
	// This parameter is required.
	//
	// example:
	//
	// add
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The platform application token issued by the console. If you specify this parameter, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The list of business IDs of the primary objects.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["string_value"]
	ObjectIds []*string `json:"objectIds,omitempty" xml:"objectIds,omitempty" type:"Repeated"`
	// The object type, such as customer. This parameter has a value when type is set to mention.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The name of the digital employee (the name of the operating object, optional).
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credential (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The effective tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s TogglePrimaryObjectFavoriteRequest) String() string {
	return dara.Prettify(s)
}

func (s TogglePrimaryObjectFavoriteRequest) GoString() string {
	return s.String()
}

func (s *TogglePrimaryObjectFavoriteRequest) GetAction() *string {
	return s.Action
}

func (s *TogglePrimaryObjectFavoriteRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *TogglePrimaryObjectFavoriteRequest) GetObjectIds() []*string {
	return s.ObjectIds
}

func (s *TogglePrimaryObjectFavoriteRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *TogglePrimaryObjectFavoriteRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *TogglePrimaryObjectFavoriteRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *TogglePrimaryObjectFavoriteRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *TogglePrimaryObjectFavoriteRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *TogglePrimaryObjectFavoriteRequest) SetAction(v string) *TogglePrimaryObjectFavoriteRequest {
	s.Action = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetAppToken(v string) *TogglePrimaryObjectFavoriteRequest {
	s.AppToken = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetObjectIds(v []*string) *TogglePrimaryObjectFavoriteRequest {
	s.ObjectIds = v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetObjectType(v string) *TogglePrimaryObjectFavoriteRequest {
	s.ObjectType = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetOperatingObjectName(v string) *TogglePrimaryObjectFavoriteRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetOpsUserCode(v string) *TogglePrimaryObjectFavoriteRequest {
	s.OpsUserCode = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetOpsUserId(v string) *TogglePrimaryObjectFavoriteRequest {
	s.OpsUserId = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) SetTenantId(v string) *TogglePrimaryObjectFavoriteRequest {
	s.TenantId = &v
	return s
}

func (s *TogglePrimaryObjectFavoriteRequest) Validate() error {
	return dara.Validate(s)
}
