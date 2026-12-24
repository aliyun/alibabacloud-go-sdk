// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutLayerACLRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAcl(v string) *PutLayerACLRequest
	GetAcl() *string
	SetPublic(v string) *PutLayerACLRequest
	GetPublic() *string
}

type PutLayerACLRequest struct {
	// Sets the access permissions for the layer. Valid values:
	//
	// - 1: Public.
	//
	// - 0: Private.
	//
	// Default value: 0.
	//
	// example:
	//
	// 1
	Acl *string `json:"acl,omitempty" xml:"acl,omitempty"`
	// Deprecated
	//
	// Specifies whether the layer is public. Valid values: true and false.
	//
	// example:
	//
	// true
	Public *string `json:"public,omitempty" xml:"public,omitempty"`
}

func (s PutLayerACLRequest) String() string {
	return dara.Prettify(s)
}

func (s PutLayerACLRequest) GoString() string {
	return s.String()
}

func (s *PutLayerACLRequest) GetAcl() *string {
	return s.Acl
}

func (s *PutLayerACLRequest) GetPublic() *string {
	return s.Public
}

func (s *PutLayerACLRequest) SetAcl(v string) *PutLayerACLRequest {
	s.Acl = &v
	return s
}

func (s *PutLayerACLRequest) SetPublic(v string) *PutLayerACLRequest {
	s.Public = &v
	return s
}

func (s *PutLayerACLRequest) Validate() error {
	return dara.Validate(s)
}
