// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddMyFocusResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResExt(v string) *AddMyFocusResourceRequest
	GetResExt() *string
	SetResName(v string) *AddMyFocusResourceRequest
	GetResName() *string
	SetResType(v string) *AddMyFocusResourceRequest
	GetResType() *string
}

type AddMyFocusResourceRequest struct {
	// The optional extended information saved with the focus entry. The console saves the region where the resource is located as a JSON string.
	//
	// example:
	//
	// {"regionId":"cn-hangzhou"}
	ResExt *string `json:"resExt,omitempty" xml:"resExt,omitempty"`
	// The name of the resource to focus on. Use the project name for projects and the quota name for quotas.
	//
	// example:
	//
	// example_project
	ResName *string `json:"resName,omitempty" xml:"resName,omitempty"`
	// The type of the resource to focus on. Use PROJECT for projects.
	//
	// example:
	//
	// PROJECT
	ResType *string `json:"resType,omitempty" xml:"resType,omitempty"`
}

func (s AddMyFocusResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s AddMyFocusResourceRequest) GoString() string {
	return s.String()
}

func (s *AddMyFocusResourceRequest) GetResExt() *string {
	return s.ResExt
}

func (s *AddMyFocusResourceRequest) GetResName() *string {
	return s.ResName
}

func (s *AddMyFocusResourceRequest) GetResType() *string {
	return s.ResType
}

func (s *AddMyFocusResourceRequest) SetResExt(v string) *AddMyFocusResourceRequest {
	s.ResExt = &v
	return s
}

func (s *AddMyFocusResourceRequest) SetResName(v string) *AddMyFocusResourceRequest {
	s.ResName = &v
	return s
}

func (s *AddMyFocusResourceRequest) SetResType(v string) *AddMyFocusResourceRequest {
	s.ResType = &v
	return s
}

func (s *AddMyFocusResourceRequest) Validate() error {
	return dara.Validate(s)
}
