// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSavedQueryResource interface {
	dara.Model
	String() string
	GoString() string
	SetProvider(v string) *SavedQueryResource
	GetProvider() *string
	SetSpec(v string) *SavedQueryResource
	GetSpec() *string
}

type SavedQueryResource struct {
	// 资源提供方，固定为 DLF。
	//
	// This parameter is required.
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
	// 可扩展的 Fusion tier 标识，例如 standard、preview。非空且不能全为空白，最多 32 个 Unicode 字符；保存时不校验规格是否已启用。
	//
	// This parameter is required.
	//
	// example:
	//
	// standard
	Spec *string `json:"spec,omitempty" xml:"spec,omitempty"`
}

func (s SavedQueryResource) String() string {
	return dara.Prettify(s)
}

func (s SavedQueryResource) GoString() string {
	return s.String()
}

func (s *SavedQueryResource) GetProvider() *string {
	return s.Provider
}

func (s *SavedQueryResource) GetSpec() *string {
	return s.Spec
}

func (s *SavedQueryResource) SetProvider(v string) *SavedQueryResource {
	s.Provider = &v
	return s
}

func (s *SavedQueryResource) SetSpec(v string) *SavedQueryResource {
	s.Spec = &v
	return s
}

func (s *SavedQueryResource) Validate() error {
	return dara.Validate(s)
}
