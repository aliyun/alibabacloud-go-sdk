// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveMyFocusResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResName(v string) *RemoveMyFocusResourceRequest
	GetResName() *string
	SetResType(v string) *RemoveMyFocusResourceRequest
	GetResType() *string
}

type RemoveMyFocusResourceRequest struct {
	// The name of the project or quota to unwatch.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_project
	ResName *string `json:"resName,omitempty" xml:"resName,omitempty"`
	// The type of the resource to unwatch. Use PROJECT for projects.
	//
	// This parameter is required.
	//
	// example:
	//
	// PROJECT
	ResType *string `json:"resType,omitempty" xml:"resType,omitempty"`
}

func (s RemoveMyFocusResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveMyFocusResourceRequest) GoString() string {
	return s.String()
}

func (s *RemoveMyFocusResourceRequest) GetResName() *string {
	return s.ResName
}

func (s *RemoveMyFocusResourceRequest) GetResType() *string {
	return s.ResType
}

func (s *RemoveMyFocusResourceRequest) SetResName(v string) *RemoveMyFocusResourceRequest {
	s.ResName = &v
	return s
}

func (s *RemoveMyFocusResourceRequest) SetResType(v string) *RemoveMyFocusResourceRequest {
	s.ResType = &v
	return s
}

func (s *RemoveMyFocusResourceRequest) Validate() error {
	return dara.Validate(s)
}
