// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetType(v string) *GetImageRequest
	GetType() *string
}

type GetImageRequest struct {
	// The type of the image. Valid values: custom (custom image, default) and builtin (built-in image).
	//
	// example:
	//
	// custom
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetImageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetImageRequest) GoString() string {
	return s.String()
}

func (s *GetImageRequest) GetType() *string {
	return s.Type
}

func (s *GetImageRequest) SetType(v string) *GetImageRequest {
	s.Type = &v
	return s
}

func (s *GetImageRequest) Validate() error {
	return dara.Validate(s)
}
