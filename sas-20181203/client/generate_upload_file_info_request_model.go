// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateUploadFileInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetType(v string) *GenerateUploadFileInfoRequest
	GetType() *string
}

type GenerateUploadFileInfoRequest struct {
	// The upload type. Default value: **Feedback**. Valid values:
	//
	// - **Feedback**: Feedback upload.
	//
	// example:
	//
	// Feedback
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GenerateUploadFileInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateUploadFileInfoRequest) GoString() string {
	return s.String()
}

func (s *GenerateUploadFileInfoRequest) GetType() *string {
	return s.Type
}

func (s *GenerateUploadFileInfoRequest) SetType(v string) *GenerateUploadFileInfoRequest {
	s.Type = &v
	return s
}

func (s *GenerateUploadFileInfoRequest) Validate() error {
	return dara.Validate(s)
}
