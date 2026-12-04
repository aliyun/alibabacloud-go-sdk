// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPersonalSourcesByObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListPersonalSourcesByObjectRequest
	GetAppToken() *string
	SetGraphName(v string) *ListPersonalSourcesByObjectRequest
	GetGraphName() *string
	SetObjectId(v string) *ListPersonalSourcesByObjectRequest
	GetObjectId() *string
	SetObjectType(v string) *ListPersonalSourcesByObjectRequest
	GetObjectType() *string
	SetOpsUserCode(v string) *ListPersonalSourcesByObjectRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListPersonalSourcesByObjectRequest
	GetOpsUserId() *string
	SetPage(v int64) *ListPersonalSourcesByObjectRequest
	GetPage() *int64
	SetPageSize(v int64) *ListPersonalSourcesByObjectRequest
	GetPageSize() *int64
	SetTenantId(v string) *ListPersonalSourcesByObjectRequest
	GetTenantId() *string
}

type ListPersonalSourcesByObjectRequest struct {
	// token
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the graph. You can call listGraphs to obtain the value.
	//
	// This parameter is required.
	//
	// example:
	//
	// crm_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The ID of the associated variable.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleObjectId
	ObjectId *string `json:"objectId,omitempty" xml:"objectId,omitempty"`
	// The object type, such as customer. This parameter has a value when type is set to mention.
	//
	// This parameter is required.
	//
	// example:
	//
	// contract
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The code of the operator.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The page size.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListPersonalSourcesByObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPersonalSourcesByObjectRequest) GoString() string {
	return s.String()
}

func (s *ListPersonalSourcesByObjectRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListPersonalSourcesByObjectRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *ListPersonalSourcesByObjectRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListPersonalSourcesByObjectRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListPersonalSourcesByObjectRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListPersonalSourcesByObjectRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListPersonalSourcesByObjectRequest) GetPage() *int64 {
	return s.Page
}

func (s *ListPersonalSourcesByObjectRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListPersonalSourcesByObjectRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListPersonalSourcesByObjectRequest) SetAppToken(v string) *ListPersonalSourcesByObjectRequest {
	s.AppToken = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetGraphName(v string) *ListPersonalSourcesByObjectRequest {
	s.GraphName = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetObjectId(v string) *ListPersonalSourcesByObjectRequest {
	s.ObjectId = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetObjectType(v string) *ListPersonalSourcesByObjectRequest {
	s.ObjectType = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetOpsUserCode(v string) *ListPersonalSourcesByObjectRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetOpsUserId(v string) *ListPersonalSourcesByObjectRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetPage(v int64) *ListPersonalSourcesByObjectRequest {
	s.Page = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetPageSize(v int64) *ListPersonalSourcesByObjectRequest {
	s.PageSize = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) SetTenantId(v string) *ListPersonalSourcesByObjectRequest {
	s.TenantId = &v
	return s
}

func (s *ListPersonalSourcesByObjectRequest) Validate() error {
	return dara.Validate(s)
}
