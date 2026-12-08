// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceAttributeCheckRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMerchantUserId(v string) *FaceAttributeCheckRequest
	GetMerchantUserId() *string
	SetSourceFacePicture(v string) *FaceAttributeCheckRequest
	GetSourceFacePicture() *string
	SetSourceFacePictureFile(v string) *FaceAttributeCheckRequest
	GetSourceFacePictureFile() *string
	SetSourceFacePictureUrl(v string) *FaceAttributeCheckRequest
	GetSourceFacePictureUrl() *string
}

type FaceAttributeCheckRequest struct {
	MerchantUserId        *string `json:"MerchantUserId,omitempty" xml:"MerchantUserId,omitempty"`
	SourceFacePicture     *string `json:"SourceFacePicture,omitempty" xml:"SourceFacePicture,omitempty"`
	SourceFacePictureFile *string `json:"SourceFacePictureFile,omitempty" xml:"SourceFacePictureFile,omitempty"`
	SourceFacePictureUrl  *string `json:"SourceFacePictureUrl,omitempty" xml:"SourceFacePictureUrl,omitempty"`
}

func (s FaceAttributeCheckRequest) String() string {
	return dara.Prettify(s)
}

func (s FaceAttributeCheckRequest) GoString() string {
	return s.String()
}

func (s *FaceAttributeCheckRequest) GetMerchantUserId() *string {
	return s.MerchantUserId
}

func (s *FaceAttributeCheckRequest) GetSourceFacePicture() *string {
	return s.SourceFacePicture
}

func (s *FaceAttributeCheckRequest) GetSourceFacePictureFile() *string {
	return s.SourceFacePictureFile
}

func (s *FaceAttributeCheckRequest) GetSourceFacePictureUrl() *string {
	return s.SourceFacePictureUrl
}

func (s *FaceAttributeCheckRequest) SetMerchantUserId(v string) *FaceAttributeCheckRequest {
	s.MerchantUserId = &v
	return s
}

func (s *FaceAttributeCheckRequest) SetSourceFacePicture(v string) *FaceAttributeCheckRequest {
	s.SourceFacePicture = &v
	return s
}

func (s *FaceAttributeCheckRequest) SetSourceFacePictureFile(v string) *FaceAttributeCheckRequest {
	s.SourceFacePictureFile = &v
	return s
}

func (s *FaceAttributeCheckRequest) SetSourceFacePictureUrl(v string) *FaceAttributeCheckRequest {
	s.SourceFacePictureUrl = &v
	return s
}

func (s *FaceAttributeCheckRequest) Validate() error {
	return dara.Validate(s)
}
