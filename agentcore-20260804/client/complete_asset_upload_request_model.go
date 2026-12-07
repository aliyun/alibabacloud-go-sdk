// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteAssetUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CompleteAssetUploadRequestBody) *CompleteAssetUploadRequest
	GetBody() *CompleteAssetUploadRequestBody
}

type CompleteAssetUploadRequest struct {
	// Explicitly specifies the upload session returned by BeginAssetUpload to prevent delayed confirmations from affecting subsequent uploads.
	//
	// This parameter is required.
	Body *CompleteAssetUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s CompleteAssetUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadRequest) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadRequest) GetBody() *CompleteAssetUploadRequestBody {
	return s.Body
}

func (s *CompleteAssetUploadRequest) SetBody(v *CompleteAssetUploadRequestBody) *CompleteAssetUploadRequest {
	s.Body = v
	return s
}

func (s *CompleteAssetUploadRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteAssetUploadRequestBody struct {
	// The uploadId returned by BeginAssetUpload. It must match the current upload session and the current upload target generation of the asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// upload-001
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
}

func (s CompleteAssetUploadRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CompleteAssetUploadRequestBody) GoString() string {
	return s.String()
}

func (s *CompleteAssetUploadRequestBody) GetUploadId() *string {
	return s.UploadId
}

func (s *CompleteAssetUploadRequestBody) SetUploadId(v string) *CompleteAssetUploadRequestBody {
	s.UploadId = &v
	return s
}

func (s *CompleteAssetUploadRequestBody) Validate() error {
	return dara.Validate(s)
}
