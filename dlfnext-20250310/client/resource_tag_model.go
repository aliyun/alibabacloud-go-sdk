// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResourceTag interface {
	dara.Model
	String() string
	GoString() string
	SetKey(v string) *ResourceTag
	GetKey() *string
	SetValue(v string) *ResourceTag
	GetValue() *string
}

type ResourceTag struct {
	// 标签键,最长 128 个字符
	//
	// example:
	//
	// team
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// 标签值,最长 256 个字符
	//
	// example:
	//
	// recommendation
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ResourceTag) String() string {
	return dara.Prettify(s)
}

func (s ResourceTag) GoString() string {
	return s.String()
}

func (s *ResourceTag) GetKey() *string {
	return s.Key
}

func (s *ResourceTag) GetValue() *string {
	return s.Value
}

func (s *ResourceTag) SetKey(v string) *ResourceTag {
	s.Key = &v
	return s
}

func (s *ResourceTag) SetValue(v string) *ResourceTag {
	s.Value = &v
	return s
}

func (s *ResourceTag) Validate() error {
	return dara.Validate(s)
}
