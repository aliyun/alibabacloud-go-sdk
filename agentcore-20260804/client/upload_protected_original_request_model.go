// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UploadProtectedOriginalRequestBody) *UploadProtectedOriginalRequest
	GetBody() *UploadProtectedOriginalRequestBody
}

type UploadProtectedOriginalRequest struct {
	// The content is transmitted in Base64 encoding. The decoded original file size ranges from 1 byte to 8 MiB.
	//
	// This parameter is required.
	Body *UploadProtectedOriginalRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UploadProtectedOriginalRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalRequest) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalRequest) GetBody() *UploadProtectedOriginalRequestBody {
	return s.Body
}

func (s *UploadProtectedOriginalRequest) SetBody(v *UploadProtectedOriginalRequestBody) *UploadProtectedOriginalRequest {
	s.Body = v
	return s
}

func (s *UploadProtectedOriginalRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalRequestBody struct {
	// The standard Base64 encoding of the original bytes of the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// dGVzdA==
	ContentBase64 *string `json:"contentBase64,omitempty" xml:"contentBase64,omitempty"`
	// The name and supported extension of the original document.
	//
	// This parameter is required.
	//
	// example:
	//
	// guide.txt
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
}

func (s UploadProtectedOriginalRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalRequestBody) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalRequestBody) GetContentBase64() *string {
	return s.ContentBase64
}

func (s *UploadProtectedOriginalRequestBody) GetFileName() *string {
	return s.FileName
}

func (s *UploadProtectedOriginalRequestBody) SetContentBase64(v string) *UploadProtectedOriginalRequestBody {
	s.ContentBase64 = &v
	return s
}

func (s *UploadProtectedOriginalRequestBody) SetFileName(v string) *UploadProtectedOriginalRequestBody {
	s.FileName = &v
	return s
}

func (s *UploadProtectedOriginalRequestBody) Validate() error {
	return dara.Validate(s)
}
