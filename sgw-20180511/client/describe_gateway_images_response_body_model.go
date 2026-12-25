// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayImagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayImagesResponseBody
	GetCode() *string
	SetImages(v *DescribeGatewayImagesResponseBodyImages) *DescribeGatewayImagesResponseBody
	GetImages() *DescribeGatewayImagesResponseBodyImages
	SetMessage(v string) *DescribeGatewayImagesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayImagesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayImagesResponseBody
	GetSuccess() *bool
}

type DescribeGatewayImagesResponseBody struct {
	// The status code. A value of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code   *string                                  `json:"Code,omitempty" xml:"Code,omitempty"`
	Images *DescribeGatewayImagesResponseBodyImages `json:"Images,omitempty" xml:"Images,omitempty" type:"Struct"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 30DFF66156-3672-4204-B708-24389F01FC77
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayImagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayImagesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayImagesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayImagesResponseBody) GetImages() *DescribeGatewayImagesResponseBodyImages {
	return s.Images
}

func (s *DescribeGatewayImagesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayImagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayImagesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayImagesResponseBody) SetCode(v string) *DescribeGatewayImagesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayImagesResponseBody) SetImages(v *DescribeGatewayImagesResponseBodyImages) *DescribeGatewayImagesResponseBody {
	s.Images = v
	return s
}

func (s *DescribeGatewayImagesResponseBody) SetMessage(v string) *DescribeGatewayImagesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayImagesResponseBody) SetRequestId(v string) *DescribeGatewayImagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayImagesResponseBody) SetSuccess(v bool) *DescribeGatewayImagesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayImagesResponseBody) Validate() error {
	if s.Images != nil {
		if err := s.Images.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayImagesResponseBodyImages struct {
	Image []*DescribeGatewayImagesResponseBodyImagesImage `json:"Image,omitempty" xml:"Image,omitempty" type:"Repeated"`
}

func (s DescribeGatewayImagesResponseBodyImages) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayImagesResponseBodyImages) GoString() string {
	return s.String()
}

func (s *DescribeGatewayImagesResponseBodyImages) GetImage() []*DescribeGatewayImagesResponseBodyImagesImage {
	return s.Image
}

func (s *DescribeGatewayImagesResponseBodyImages) SetImage(v []*DescribeGatewayImagesResponseBodyImagesImage) *DescribeGatewayImagesResponseBodyImages {
	s.Image = v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImages) Validate() error {
	if s.Image != nil {
		for _, item := range s.Image {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewayImagesResponseBodyImagesImage struct {
	Description  *string `json:"Description,omitempty" xml:"Description,omitempty"`
	MD5          *string `json:"MD5,omitempty" xml:"MD5,omitempty"`
	ModifiedDate *string `json:"ModifiedDate,omitempty" xml:"ModifiedDate,omitempty"`
	Name         *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Size         *int64  `json:"Size,omitempty" xml:"Size,omitempty"`
	Title        *string `json:"Title,omitempty" xml:"Title,omitempty"`
	Type         *string `json:"Type,omitempty" xml:"Type,omitempty"`
	Url          *string `json:"Url,omitempty" xml:"Url,omitempty"`
	Version      *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeGatewayImagesResponseBodyImagesImage) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayImagesResponseBodyImagesImage) GoString() string {
	return s.String()
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetDescription() *string {
	return s.Description
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetMD5() *string {
	return s.MD5
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetModifiedDate() *string {
	return s.ModifiedDate
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetName() *string {
	return s.Name
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetSize() *int64 {
	return s.Size
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetTitle() *string {
	return s.Title
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetType() *string {
	return s.Type
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetUrl() *string {
	return s.Url
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) GetVersion() *string {
	return s.Version
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetDescription(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Description = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetMD5(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.MD5 = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetModifiedDate(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.ModifiedDate = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetName(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Name = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetSize(v int64) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Size = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetTitle(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Title = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetType(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Type = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetUrl(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Url = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) SetVersion(v string) *DescribeGatewayImagesResponseBodyImagesImage {
	s.Version = &v
	return s
}

func (s *DescribeGatewayImagesResponseBodyImagesImage) Validate() error {
	return dara.Validate(s)
}
