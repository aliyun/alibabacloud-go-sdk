// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMyFocusResourceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResTypesShrink(v string) *ListMyFocusResourceShrinkRequest
	GetResTypesShrink() *string
}

type ListMyFocusResourceShrinkRequest struct {
	// Filters the results by the specified resource types. If this parameter is omitted, all watched resources of the current caller are queried.
	ResTypesShrink *string `json:"resTypes,omitempty" xml:"resTypes,omitempty"`
}

func (s ListMyFocusResourceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMyFocusResourceShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListMyFocusResourceShrinkRequest) GetResTypesShrink() *string {
	return s.ResTypesShrink
}

func (s *ListMyFocusResourceShrinkRequest) SetResTypesShrink(v string) *ListMyFocusResourceShrinkRequest {
	s.ResTypesShrink = &v
	return s
}

func (s *ListMyFocusResourceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
