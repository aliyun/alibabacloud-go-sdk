// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObjectVersionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *GetObjectVersionsRequest
	GetEnv() *string
	SetId(v int64) *GetObjectVersionsRequest
	GetId() *int64
	SetOpTenantId(v int64) *GetObjectVersionsRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetObjectVersionsRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetObjectVersionsRequest
	GetProjectId() *int64
	SetType(v string) *GetObjectVersionsRequest
	GetType() *string
}

type GetObjectVersionsRequest struct {
	// The environment to query.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The ID of the modeling object.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The project ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The modeling object type.
	//
	// This parameter is required.
	//
	// example:
	//
	// ATOM_INDEX
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetObjectVersionsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetObjectVersionsRequest) GoString() string {
	return s.String()
}

func (s *GetObjectVersionsRequest) GetEnv() *string {
	return s.Env
}

func (s *GetObjectVersionsRequest) GetId() *int64 {
	return s.Id
}

func (s *GetObjectVersionsRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetObjectVersionsRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetObjectVersionsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetObjectVersionsRequest) GetType() *string {
	return s.Type
}

func (s *GetObjectVersionsRequest) SetEnv(v string) *GetObjectVersionsRequest {
	s.Env = &v
	return s
}

func (s *GetObjectVersionsRequest) SetId(v int64) *GetObjectVersionsRequest {
	s.Id = &v
	return s
}

func (s *GetObjectVersionsRequest) SetOpTenantId(v int64) *GetObjectVersionsRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetObjectVersionsRequest) SetOpUserId(v string) *GetObjectVersionsRequest {
	s.OpUserId = &v
	return s
}

func (s *GetObjectVersionsRequest) SetProjectId(v int64) *GetObjectVersionsRequest {
	s.ProjectId = &v
	return s
}

func (s *GetObjectVersionsRequest) SetType(v string) *GetObjectVersionsRequest {
	s.Type = &v
	return s
}

func (s *GetObjectVersionsRequest) Validate() error {
	return dara.Validate(s)
}
