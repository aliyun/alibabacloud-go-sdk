// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAclAuthInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActionType(v string) *GetAclAuthInfoRequest
	GetActionType() *string
	SetBody(v []*string) *GetAclAuthInfoRequest
	GetBody() []*string
	SetObjectType(v string) *GetAclAuthInfoRequest
	GetObjectType() *string
	SetSchemaName(v string) *GetAclAuthInfoRequest
	GetSchemaName() *string
}

type GetAclAuthInfoRequest struct {
	// The operation to be checked. Valid values: SELECT and DESCRIBE.
	//
	// This parameter is required.
	//
	// example:
	//
	// SELECT
	ActionType *string `json:"actionType,omitempty" xml:"actionType,omitempty"`
	// The array of object names for which permissions need to be checked. The objects in the array must belong to the same project, schema, and object type.
	//
	// example:
	//
	// ["sales_daily"]
	Body []*string `json:"body,omitempty" xml:"body,omitempty" type:"Repeated"`
	// The object type to be checked. Valid values: TABLE, FUNCTION, and RESOURCE.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The name of the schema to which the object belongs.
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
}

func (s GetAclAuthInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAclAuthInfoRequest) GoString() string {
	return s.String()
}

func (s *GetAclAuthInfoRequest) GetActionType() *string {
	return s.ActionType
}

func (s *GetAclAuthInfoRequest) GetBody() []*string {
	return s.Body
}

func (s *GetAclAuthInfoRequest) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetAclAuthInfoRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *GetAclAuthInfoRequest) SetActionType(v string) *GetAclAuthInfoRequest {
	s.ActionType = &v
	return s
}

func (s *GetAclAuthInfoRequest) SetBody(v []*string) *GetAclAuthInfoRequest {
	s.Body = v
	return s
}

func (s *GetAclAuthInfoRequest) SetObjectType(v string) *GetAclAuthInfoRequest {
	s.ObjectType = &v
	return s
}

func (s *GetAclAuthInfoRequest) SetSchemaName(v string) *GetAclAuthInfoRequest {
	s.SchemaName = &v
	return s
}

func (s *GetAclAuthInfoRequest) Validate() error {
	return dara.Validate(s)
}
