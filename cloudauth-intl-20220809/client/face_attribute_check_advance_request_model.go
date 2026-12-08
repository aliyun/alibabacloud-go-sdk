// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iFaceAttributeCheckAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMerchantUserId(v string) *FaceAttributeCheckAdvanceRequest
	GetMerchantUserId() *string
	SetSourceFacePicture(v string) *FaceAttributeCheckAdvanceRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFileObject(v io.Reader) *FaceAttributeCheckAdvanceRequest
	GetSourceFacePictureFileObject() io.Reader
	SetSourceFacePictureUrl(v string) *FaceAttributeCheckAdvanceRequest
	GetSourceFacePictureUrl() *string
}

type FaceAttributeCheckAdvanceRequest struct {
	MerchantUserId              *string   `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	SourceFacePicture           *string   `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	SourceFacePictureFileObject io.Reader `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	SourceFacePictureUrl        *string   `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceAttributeCheckAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceAttributeCheckAdvanceRequest) GoString() string {
	return s.String()
}

func (s *FaceAttributeCheckAdvanceRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceAttributeCheckAdvanceRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceAttributeCheckAdvanceRequest) GetSourceFacePictureFileObject() io.Reader {
	return s.SourceFacePictureFileObject
}

func (s *FaceAttributeCheckAdvanceRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceAttributeCheckAdvanceRequest) SetMerchantUserId(v string) *FaceAttributeCheckAdvanceRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceAttributeCheckAdvanceRequest) SetSourceFacePicture(v string) *FaceAttributeCheckAdvanceRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceAttributeCheckAdvanceRequest) SetSourceFacePictureFileObject(v io.Reader) *FaceAttributeCheckAdvanceRequest {
	s.SourceFacePictureFileObject = v
	return s
}

func (s *FaceAttributeCheckAdvanceRequest) SetSourceFacePictureUrl(v string) *FaceAttributeCheckAdvanceRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceAttributeCheckAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
