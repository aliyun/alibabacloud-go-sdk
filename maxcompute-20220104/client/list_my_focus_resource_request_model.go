// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMyFocusResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResTypes(v []*string) *ListMyFocusResourceRequest
	GetResTypes() []*string
}

type ListMyFocusResourceRequest struct {
	// Filters the results by the specified resource types. If this parameter is omitted, all watched resources of the current caller are queried.
	ResTypes []*string `json:"resTypes,omitempty" xml:"resTypes,omitempty" type:"Repeated"`
}

func (s ListMyFocusResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMyFocusResourceRequest) GoString() string {
	return s.String()
}

func (s *ListMyFocusResourceRequest) GetResTypes() []*string {
	return s.ResTypes
}

func (s *ListMyFocusResourceRequest) SetResTypes(v []*string) *ListMyFocusResourceRequest {
	s.ResTypes = v
	return s
}

func (s *ListMyFocusResourceRequest) Validate() error {
	return dara.Validate(s)
}
